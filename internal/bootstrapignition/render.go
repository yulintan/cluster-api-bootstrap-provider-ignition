package bootstrapignition

import (
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"

	bootstrapv1 "github.com/yulintan/cluster-api-bootstrap-provider-ignition/api/v1alpha1"
)

const (
	defaultIgnitionVersion = "3.4.0"
	defaultCRISocket       = "unix:///var/run/crio/crio.sock"
	joinScriptPath         = "/usr/local/bin/kubeadm-join.sh"
)

type RenderInput struct {
	IgnitionVersion   string
	Files             []bootstrapv1.IgnitionFile
	SystemdUnits      []bootstrapv1.IgnitionSystemdUnit
	APIServerEndpoint string
	Token             string
	CACertHash        string
	CRISocket         string
	KubeletExtraArgs  map[string]string
}

type ignitionConfig struct {
	Ignition ignitionSection `json:"ignition"`
	Storage  storageSection  `json:"storage,omitempty"`
	Systemd  systemdSection  `json:"systemd,omitempty"`
}

type ignitionSection struct {
	Version string `json:"version"`
}

type storageSection struct {
	Files []ignitionFile `json:"files,omitempty"`
}

type ignitionFile struct {
	Path      string         `json:"path"`
	Mode      *int           `json:"mode,omitempty"`
	User      *nameRef       `json:"user,omitempty"`
	Group     *nameRef       `json:"group,omitempty"`
	Contents  fileContents   `json:"contents"`
	Append    []fileContents `json:"append,omitempty"`
	Overwrite *bool          `json:"overwrite,omitempty"`
}

type nameRef struct {
	Name string `json:"name,omitempty"`
}

type fileContents struct {
	Source string `json:"source"`
}

type systemdSection struct {
	Units []systemdUnit `json:"units,omitempty"`
}

type systemdUnit struct {
	Name     string `json:"name"`
	Enabled  *bool  `json:"enabled,omitempty"`
	Mask     *bool  `json:"mask,omitempty"`
	Contents string `json:"contents,omitempty"`
}

func Render(input RenderInput) ([]byte, error) {
	version := input.IgnitionVersion
	if version == "" {
		version = defaultIgnitionVersion
	}
	criSocket := input.CRISocket
	if criSocket == "" {
		criSocket = defaultCRISocket
	}
	if input.APIServerEndpoint == "" {
		return nil, fmt.Errorf("api server endpoint is required")
	}
	if input.Token == "" {
		return nil, fmt.Errorf("kubeadm token is required")
	}
	if input.CACertHash == "" {
		return nil, fmt.Errorf("kubeadm CA cert hash is required")
	}

	files := make([]ignitionFile, 0, len(input.Files)+1)
	for _, f := range input.Files {
		contents := fileContents{Source: dataURL(f.Contents)}
		file := ignitionFile{
			Path:      f.Path,
			Mode:      f.Mode,
			Contents:  contents,
			Overwrite: f.Overwrite,
		}
		if f.UserName != "" {
			file.User = &nameRef{Name: f.UserName}
		}
		if f.GroupName != "" {
			file.Group = &nameRef{Name: f.GroupName}
		}
		if f.Append {
			file.Contents = fileContents{}
			file.Append = []fileContents{contents}
		}
		files = append(files, file)
	}

	mode := 493
	files = append(files, ignitionFile{
		Path:      joinScriptPath,
		Mode:      &mode,
		Overwrite: boolPtr(true),
		Contents:  fileContents{Source: dataURL(joinScript(input.APIServerEndpoint, input.Token, input.CACertHash, criSocket, input.KubeletExtraArgs))},
	})

	units := make([]systemdUnit, 0, len(input.SystemdUnits)+3)
	for _, u := range input.SystemdUnits {
		units = append(units, systemdUnit{
			Name:     u.Name,
			Enabled:  u.Enabled,
			Mask:     u.Mask,
			Contents: u.Contents,
		})
	}
	units = append(units,
		systemdUnit{Name: "crio.service", Enabled: boolPtr(true)},
		systemdUnit{Name: "kubelet.service", Enabled: boolPtr(true)},
		systemdUnit{Name: "kubeadm-join.service", Enabled: boolPtr(true), Contents: kubeadmJoinUnit()},
	)

	cfg := ignitionConfig{
		Ignition: ignitionSection{Version: version},
		Storage:  storageSection{Files: files},
		Systemd:  systemdSection{Units: units},
	}
	return json.MarshalIndent(cfg, "", "  ")
}

func joinScript(endpoint, token, caCertHash, criSocket string, kubeletExtraArgs map[string]string) string {
	args := map[string]string{
		"cloud-provider": "external",
	}
	for k, v := range kubeletExtraArgs {
		args[k] = v
	}
	if _, ok := args["provider-id"]; !ok {
		args["provider-id"] = "__CABPI_OPENSTACK_PROVIDER_ID__"
	}

	keys := make([]string, 0, len(args))
	for k := range args {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	pairs := make([]string, 0, len(keys))
	for _, k := range keys {
		pairs = append(pairs, fmt.Sprintf("%s=%s", k, args[k]))
	}

	kubeletArgs := shellDoubleQuote(strings.Join(pairs, ","))
	kubeletArgs = strings.ReplaceAll(kubeletArgs, "__CABPI_OPENSTACK_PROVIDER_ID__", "${PROVIDER_ID}")

	return fmt.Sprintf(`#!/usr/bin/env bash
set -euo pipefail

openstack_provider_id() {
  local metadata
  metadata="$(curl -fsSL http://169.254.169.254/openstack/latest/meta_data.json)"
  printf 'openstack:///%%s' "$(printf '%%s' "${metadata}" | sed -n 's/.*"uuid"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p')"
}

PROVIDER_ID="$(openstack_provider_id)"

if [ -f /var/lib/kubelet/kubeadm-flags.env ]; then
  exit 0
fi

kubeadm join %s \
  --token %s \
  --discovery-token-ca-cert-hash sha256:%s \
  --cri-socket %s \
  --node-name "$(hostname)" \
  --kubelet-extra-args %s
`, shellQuote(endpoint), shellQuote(token), shellQuote(strings.TrimPrefix(caCertHash, "sha256:")), shellQuote(criSocket), kubeletArgs)
}

func kubeadmJoinUnit() string {
	return `[Unit]
Description=Join Kubernetes cluster with kubeadm
After=network-online.target crio.service
Wants=network-online.target
Requires=crio.service

[Service]
Type=oneshot
ExecStart=/usr/local/bin/kubeadm-join.sh
RemainAfterExit=yes

[Install]
WantedBy=multi-user.target
`
}

func dataURL(s string) string {
	return "data:," + url.PathEscape(s)
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

func shellDoubleQuote(s string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`")
	return `"` + replacer.Replace(s) + `"`
}

func boolPtr(v bool) *bool {
	return &v
}
