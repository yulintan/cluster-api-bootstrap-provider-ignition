# Cluster API Bootstrap Provider Ignition

`cluster-api-bootstrap-provider-ignition` is a small CAPI bootstrap provider for
Ignition-based operating systems such as Fedora CoreOS, Flatcar, and RHCOS.

The provider implements the CAPI bootstrap contract by watching
`IgnitionKubeadmConfig` resources and creating bootstrap Secrets whose `value`
key contains Ignition v3 JSON. Infrastructure providers such as CAPO can pass
that Secret value to the VM as user-data.

## Status

This is an initial worker-node implementation:

- `IgnitionKubeadmConfigTemplate` can be referenced from `MachineDeployment`.
- CAPI clones the template into per-Machine `IgnitionKubeadmConfig` objects.
- The controller renders Ignition v3 JSON.
- The controller writes a bootstrap Secret with key `value`.
- The join token and CA hash are currently supplied inline or through a
  management-cluster Secret.

Automatic workload-cluster bootstrap token creation and rotation is the next
major feature.

## Install

Build and push the manager image:

```bash
make docker-build IMG=ghcr.io/yulintan/cluster-api-bootstrap-provider-ignition:latest
make docker-push IMG=ghcr.io/yulintan/cluster-api-bootstrap-provider-ignition:latest
```

Deploy the CRDs, RBAC, and controller:

```bash
kubectl apply -k config/default
```

If you use a different image, patch `config/manager/manager.yaml` before
deploying.

## Use From CAPI

Point the Machine bootstrap reference at this provider:

```yaml
bootstrap:
  configRef:
    apiVersion: bootstrap.ignition.cluster.x-k8s.io/v1alpha1
    kind: IgnitionKubeadmConfigTemplate
    name: example-md-0-fcos-crio
```

Then create the matching template:

```yaml
apiVersion: bootstrap.ignition.cluster.x-k8s.io/v1alpha1
kind: IgnitionKubeadmConfigTemplate
metadata:
  name: example-md-0-fcos-crio
spec:
  template:
    spec:
      ignitionVersion: 3.4.0
      kubeadmJoin:
        token:
          secretRef:
            name: example-kubeadm-join
            key: token
        caCertHash:
          secretRef:
            name: example-kubeadm-join
            key: caCertHash
        criSocket: unix:///var/run/crio/crio.sock
```

See `examples/fcos-worker-nodegroup.yaml` for a fuller FCOS/CRI-O worker
example.

## Bootstrap Secret Contract

For each `IgnitionKubeadmConfig`, the controller creates:

```yaml
apiVersion: v1
kind: Secret
type: Opaque
data:
  value: <ignition-json>
```

It then sets:

```yaml
status:
  ready: true
  dataSecretName: <generated-secret-name>
```

That is the CAPI bootstrap-provider contract consumed by CAPI and CAPO.
