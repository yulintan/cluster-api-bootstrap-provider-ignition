package controller

import (
	"context"
	"fmt"
	"strconv"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clusterv1 "sigs.k8s.io/cluster-api/api/v1beta1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	bootstrapv1 "github.com/yulintan/cluster-api-bootstrap-provider-ignition/api/v1alpha1"
	"github.com/yulintan/cluster-api-bootstrap-provider-ignition/internal/bootstrapignition"
)

const bootstrapSecretKey = "value"

type IgnitionKubeadmConfigReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

func (r *IgnitionKubeadmConfigReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	var cfg bootstrapv1.IgnitionKubeadmConfig
	if err := r.Get(ctx, req.NamespacedName, &cfg); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	machine, err := r.ownerMachine(ctx, &cfg)
	if err != nil {
		return ctrl.Result{RequeueAfter: defaultRequeue}, r.markFailure(ctx, &cfg, "WaitingForMachine", err.Error())
	}

	var cluster clusterv1.Cluster
	if err := r.Get(ctx, types.NamespacedName{Namespace: cfg.Namespace, Name: machine.Spec.ClusterName}, &cluster); err != nil {
		return ctrl.Result{RequeueAfter: defaultRequeue}, r.markFailure(ctx, &cfg, "ClusterNotFound", err.Error())
	}

	endpoint := cfg.Spec.KubeadmJoin.APIServerEndpoint
	if endpoint == "" {
		if cluster.Spec.ControlPlaneEndpoint.Host == "" || cluster.Spec.ControlPlaneEndpoint.Port == 0 {
			return ctrl.Result{RequeueAfter: defaultRequeue}, r.markFailure(ctx, &cfg, "WaitingForControlPlaneEndpoint", "cluster controlPlaneEndpoint is not available")
		}
		endpoint = cluster.Spec.ControlPlaneEndpoint.Host + ":" + strconv.Itoa(int(cluster.Spec.ControlPlaneEndpoint.Port))
	}

	token, err := r.resolveValue(ctx, cfg.Namespace, cfg.Spec.KubeadmJoin.Token)
	if err != nil {
		return ctrl.Result{RequeueAfter: defaultRequeue}, r.markFailure(ctx, &cfg, "TokenNotFound", err.Error())
	}
	caHash, err := r.resolveValue(ctx, cfg.Namespace, cfg.Spec.KubeadmJoin.CACertHash)
	if err != nil {
		return ctrl.Result{RequeueAfter: defaultRequeue}, r.markFailure(ctx, &cfg, "CACertHashNotFound", err.Error())
	}

	ignition, err := bootstrapignition.Render(bootstrapignition.RenderInput{
		IgnitionVersion:   cfg.Spec.IgnitionVersion,
		Files:             cfg.Spec.Files,
		SystemdUnits:      cfg.Spec.SystemdUnits,
		APIServerEndpoint: endpoint,
		Token:             token,
		CACertHash:        caHash,
		CRISocket:         cfg.Spec.KubeadmJoin.CRISocket,
		KubeletExtraArgs:  cfg.Spec.KubeadmJoin.KubeletExtraArgs,
	})
	if err != nil {
		return ctrl.Result{}, r.markFailure(ctx, &cfg, "RenderFailed", err.Error())
	}

	secretName := cfg.Name + "-bootstrap"
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      secretName,
			Namespace: cfg.Namespace,
		},
	}
	_, err = controllerutil.CreateOrUpdate(ctx, r.Client, secret, func() error {
		secret.Type = corev1.SecretTypeOpaque
		if secret.Data == nil {
			secret.Data = map[string][]byte{}
		}
		secret.Data[bootstrapSecretKey] = ignition
		secret.Labels = mergeStringMap(secret.Labels, map[string]string{
			clusterv1.ClusterNameLabel: cluster.Name,
		})
		return controllerutil.SetControllerReference(&cfg, secret, r.Scheme)
	})
	if err != nil {
		return ctrl.Result{}, r.markFailure(ctx, &cfg, "SecretCreateFailed", err.Error())
	}

	if cfg.Status.Ready && cfg.Status.DataSecretName == secretName && cfg.Status.FailureReason == "" && cfg.Status.FailureMessage == "" {
		return ctrl.Result{}, nil
	}
	cfg.Status.Ready = true
	cfg.Status.DataSecretName = secretName
	cfg.Status.FailureReason = ""
	cfg.Status.FailureMessage = ""
	if err := r.Status().Update(ctx, &cfg); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, nil
}

func (r *IgnitionKubeadmConfigReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&bootstrapv1.IgnitionKubeadmConfig{}).
		Owns(&corev1.Secret{}).
		Complete(r)
}

func (r *IgnitionKubeadmConfigReconciler) ownerMachine(ctx context.Context, cfg *bootstrapv1.IgnitionKubeadmConfig) (*clusterv1.Machine, error) {
	for _, ref := range cfg.OwnerReferences {
		if ref.Kind != "Machine" {
			continue
		}
		var machine clusterv1.Machine
		if err := r.Get(ctx, types.NamespacedName{Namespace: cfg.Namespace, Name: ref.Name}, &machine); err != nil {
			return nil, err
		}
		return &machine, nil
	}
	return nil, fmt.Errorf("IgnitionKubeadmConfig has no owning Machine")
}

func (r *IgnitionKubeadmConfigReconciler) resolveValue(ctx context.Context, namespace string, value bootstrapv1.ValueFromSecret) (string, error) {
	if value.Value != "" {
		return value.Value, nil
	}
	if value.SecretRef == nil {
		return "", fmt.Errorf("value or secretRef is required")
	}
	var secret corev1.Secret
	if err := r.Get(ctx, types.NamespacedName{Namespace: namespace, Name: value.SecretRef.Name}, &secret); err != nil {
		if apierrors.IsNotFound(err) {
			return "", fmt.Errorf("secret %q not found", value.SecretRef.Name)
		}
		return "", err
	}
	raw, ok := secret.Data[value.SecretRef.Key]
	if !ok {
		return "", fmt.Errorf("secret %q does not contain key %q", value.SecretRef.Name, value.SecretRef.Key)
	}
	return string(raw), nil
}

func (r *IgnitionKubeadmConfigReconciler) markFailure(ctx context.Context, cfg *bootstrapv1.IgnitionKubeadmConfig, reason, message string) error {
	if cfg.Status.FailureReason == reason && cfg.Status.FailureMessage == message && !cfg.Status.Ready {
		return nil
	}
	cfg.Status.Ready = false
	cfg.Status.FailureReason = reason
	cfg.Status.FailureMessage = message
	return r.Status().Update(ctx, cfg)
}

func mergeStringMap(existing map[string]string, additions map[string]string) map[string]string {
	if existing == nil {
		existing = map[string]string{}
	}
	for k, v := range additions {
		existing[k] = v
	}
	return existing
}
