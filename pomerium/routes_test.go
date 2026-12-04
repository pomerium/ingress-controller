package pomerium

import (
	"context"
	"fmt"
	"math/rand"
	"net/url"
	"sort"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/volatiletech/null/v9"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"
	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"

	"github.com/pomerium/pomerium/config"
	pb "github.com/pomerium/pomerium/pkg/grpc/config"
	"github.com/pomerium/pomerium/pkg/identity"

	_ "github.com/pomerium/ingress-controller/internal"
	"github.com/pomerium/ingress-controller/model"
)

func TestHttp01Solver(t *testing.T) {
	ptype := networkingv1.PathTypeExact
	routes, err := ingressToRoutes(context.Background(), &model.IngressConfig{
		Ingress: &networkingv1.Ingress{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "cm-acme-http-solver-9m9mw",
				Namespace: "default",
				Labels: map[string]string{
					"acme.cert-manager.io/http01-solver": "true",
				},
			},
			Spec: networkingv1.IngressSpec{
				Rules: []networkingv1.IngressRule{{
					Host: "ingress-to-create.localhost.pomerium.io",
					IngressRuleValue: networkingv1.IngressRuleValue{
						HTTP: &networkingv1.HTTPIngressRuleValue{
							Paths: []networkingv1.HTTPIngressPath{{
								Path:     "/.well-known/acme-challenge/0zdvVjgtDwEjCX6zIlynXvaP5Zekff4ZKQgezH_B4IM",
								PathType: &ptype,
								Backend: networkingv1.IngressBackend{
									Service: &networkingv1.IngressServiceBackend{
										Name: "cm-acme-http-solver-7pf4j",
										Port: networkingv1.ServiceBackendPort{Number: 8089},
									},
									Resource: &corev1.TypedLocalObjectReference{},
								},
							}},
						},
					},
				}},
			},
		},
		Services: map[types.NamespacedName]*corev1.Service{
			{Name: "cm-acme-http-solver-7pf4j", Namespace: "default"}: {
				TypeMeta: metav1.TypeMeta{},
				ObjectMeta: metav1.ObjectMeta{
					Name:      "cm-acme-http-solver-7pf4j",
					Namespace: "default",
				},
				Spec: corev1.ServiceSpec{
					Ports: []corev1.ServicePort{{
						Name:        "http",
						Protocol:    "TCP",
						AppProtocol: new(string),
						Port:        8089,
						TargetPort:  intstr.FromInt(8089),
					}},
				},
			},
		},
	})
	require.NoError(t, err)
	require.Len(t, routes, 1)
	require.True(t, routes[0].AllowPublicUnauthenticatedAccess)
	require.True(t, routes[0].PreserveHostHeader)
}

func TestIngressToRoutes(t *testing.T) {
	typePrefix := networkingv1.PathTypePrefix
	ic := &model.IngressConfig{
		Ingress: &networkingv1.Ingress{
			ObjectMeta: metav1.ObjectMeta{Name: "my-ingress", Namespace: "test"},
			Spec: networkingv1.IngressSpec{
				Rules: []networkingv1.IngressRule{{
					Host: "a.localhost.pomerium.io",
					IngressRuleValue: networkingv1.IngressRuleValue{
						HTTP: &networkingv1.HTTPIngressRuleValue{
							Paths: []networkingv1.HTTPIngressPath{{
								Path:     "/",
								PathType: &typePrefix,
								Backend: networkingv1.IngressBackend{
									Service: &networkingv1.IngressServiceBackend{
										Name: "example-svc",
										Port: networkingv1.ServiceBackendPort{Number: 8080},
									},
								},
							}},
						},
					},
				}},
			},
		},
		Services: map[types.NamespacedName]*corev1.Service{
			{Name: "example-svc", Namespace: "test"}: {},
		},
	}

	routes, err := IngressToRoutes(context.Background(), ic)
	require.NoError(t, err)
	assert.Equal(t, []config.Policy{{
		ID:   `{"n":"my-ingress","ns":"test","h":"a.localhost.pomerium.io","p":"/"}`,
		Name: "test-my-ingress-a-localhost-pomerium-io",
		From: "https://a.localhost.pomerium.io",
		To: config.WeightedURLs{{
			URL: url.URL{
				Scheme: "http",
				Host:   "example-svc.test.svc.cluster.local:8080",
			},
			LbWeight: 0,
		}},
		Prefix:           "/",
		StatName:         null.StringFrom("test-my-ingress-a-localhost-pomerium-io"),
		AllowedIDPClaims: identity.FlattenedClaims{},
		SubPolicies: []config.SubPolicy{{
			AllowedIDPClaims: identity.FlattenedClaims{},
		}},
		HealthyPanicThreshold: null.NewInt32(0, false),
	}}, routes)
}

func TestUpsertIngress(t *testing.T) {
	typePrefix := networkingv1.PathTypePrefix
	ic := &model.IngressConfig{
		Ingress: &networkingv1.Ingress{
			ObjectMeta: metav1.ObjectMeta{Name: "ingress", Namespace: "default"},
			Spec: networkingv1.IngressSpec{
				TLS: []networkingv1.IngressTLS{{
					Hosts:      []string{"service.localhost.pomerium.io"},
					SecretName: "secret",
				}},
				Rules: []networkingv1.IngressRule{{
					Host: "service.localhost.pomerium.io",
					IngressRuleValue: networkingv1.IngressRuleValue{
						HTTP: &networkingv1.HTTPIngressRuleValue{
							Paths: []networkingv1.HTTPIngressPath{{
								Path:     "/a",
								PathType: &typePrefix,
								Backend: networkingv1.IngressBackend{
									Service: &networkingv1.IngressServiceBackend{
										Name: "service",
										Port: networkingv1.ServiceBackendPort{
											Name: "http",
										},
									},
								},
							}},
						},
					},
				}},
			},
		},
		Secrets: map[types.NamespacedName]*corev1.Secret{
			{Name: "secret", Namespace: "default"}: {
				ObjectMeta: metav1.ObjectMeta{
					Name:      "secret",
					Namespace: "default",
				},
				Data: map[string][]byte{
					corev1.TLSPrivateKeyKey: []byte("A"),
					corev1.TLSCertKey:       []byte("A"),
				},
				Type: corev1.SecretTypeTLS,
			},
		},
		Services: map[types.NamespacedName]*corev1.Service{
			{Name: "service", Namespace: "default"}: {
				ObjectMeta: metav1.ObjectMeta{
					Name:      "service",
					Namespace: "default",
				},
				Spec: corev1.ServiceSpec{
					Ports: []corev1.ServicePort{{
						Name:       "http",
						Protocol:   "TCP",
						Port:       80,
						TargetPort: intstr.IntOrString{IntVal: 80},
					}},
				},
				Status: corev1.ServiceStatus{},
			},
		},
	}

	cfg := new(pb.Config)
	require.NoError(t, upsertRoutes(context.Background(), cfg, ic))
	routes, err := routeList(cfg.Routes).toMap()
	require.NoError(t, err)
	require.NotNil(t, routes[routeID{
		Name:      "ingress",
		Namespace: "default",
		Path:      "/a",
		Host:      "service.localhost.pomerium.io",
	}])

	ic.Ingress.Spec.Rules[0].HTTP.Paths = append(ic.Ingress.Spec.Rules[0].HTTP.Paths, networkingv1.HTTPIngressPath{
		Path:     "/b",
		PathType: &typePrefix,
		Backend: networkingv1.IngressBackend{
			Service: &networkingv1.IngressServiceBackend{
				Name: "service",
				Port: networkingv1.ServiceBackendPort{
					Name: "http",
				},
			},
		},
	})
	require.NoError(t, upsertRoutes(context.Background(), cfg, ic))
	routes, err = routeList(cfg.Routes).toMap()
	require.NoError(t, err)
	require.NotNil(t, routes[routeID{Name: "ingress", Namespace: "default", Path: "/a", Host: "service.localhost.pomerium.io"}])
	require.NotNil(t, routes[routeID{Name: "ingress", Namespace: "default", Path: "/b", Host: "service.localhost.pomerium.io"}])

	ic.Ingress.Spec.Rules[0].HTTP.Paths[0].Path = "/c"
	require.NoError(t, upsertRoutes(context.Background(), cfg, ic))
	routes, err = routeList(cfg.Routes).toMap()
	require.NoError(t, err)
	require.Nil(t, routes[routeID{Name: "ingress", Namespace: "default", Path: "/a", Host: "service.localhost.pomerium.io"}])
	require.NotNil(t, routes[routeID{Name: "ingress", Namespace: "default", Path: "/c", Host: "service.localhost.pomerium.io"}])
	require.NotNil(t, routes[routeID{Name: "ingress", Namespace: "default", Path: "/b", Host: "service.localhost.pomerium.io"}])
}

func TestSecureUpstream(t *testing.T) {
	typePrefix := networkingv1.PathTypePrefix
	ic := &model.IngressConfig{
		AnnotationPrefix: "p",
		Ingress: &networkingv1.Ingress{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "ingress",
				Namespace: "default",
				Annotations: map[string]string{
					fmt.Sprintf("p/%s", model.SecureUpstream): "true",
				},
			},
			Spec: networkingv1.IngressSpec{
				TLS: []networkingv1.IngressTLS{{
					Hosts:      []string{"service.localhost.pomerium.io"},
					SecretName: "secret",
				}},
				Rules: []networkingv1.IngressRule{{
					Host: "service.localhost.pomerium.io",
					IngressRuleValue: networkingv1.IngressRuleValue{
						HTTP: &networkingv1.HTTPIngressRuleValue{
							Paths: []networkingv1.HTTPIngressPath{{
								Path:     "/a",
								PathType: &typePrefix,
								Backend: networkingv1.IngressBackend{
									Service: &networkingv1.IngressServiceBackend{
										Name: "service",
										Port: networkingv1.ServiceBackendPort{
											Name: "https",
										},
									},
								},
							}},
						},
					},
				}},
			},
		},
		EndpointSlices: map[types.NamespacedName][]*discoveryv1.EndpointSlice{
			{Name: "service", Namespace: "default"}: {testEndpointSlice([]string{"1.2.3.4"}, epPort("https", 443))},
		},
		Services: map[types.NamespacedName]*corev1.Service{
			{Name: "service", Namespace: "default"}: {
				ObjectMeta: metav1.ObjectMeta{
					Name:      "service",
					Namespace: "default",
				},
				Spec: corev1.ServiceSpec{
					Ports: []corev1.ServicePort{{
						Name:       "https",
						Protocol:   "TCP",
						Port:       443,
						TargetPort: intstr.IntOrString{IntVal: 443},
					}},
				},
				Status: corev1.ServiceStatus{},
			},
		},
	}

	cfg := new(pb.Config)
	require.NoError(t, upsertRoutes(context.Background(), cfg, ic))
	routes, err := routeList(cfg.Routes).toMap()
	require.NoError(t, err)
	route := routes[routeID{
		Name:      "ingress",
		Namespace: "default",
		Path:      "/a",
		Host:      "service.localhost.pomerium.io",
	}]
	require.NotNil(t, route, "route not found in %v", routes)
	require.Equal(t, []string{
		"https://1.2.3.4:443",
	}, route.To)
}

func TestCustomSecrets(t *testing.T) {
	typePrefix := networkingv1.PathTypePrefix
	ic := &model.IngressConfig{
		AnnotationPrefix: "p",
		Ingress: &networkingv1.Ingress{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "ingress",
				Namespace: "default",
				Annotations: map[string]string{
					fmt.Sprintf("p/%s", model.SetRequestHeadersSecret):  "request-headers",
					fmt.Sprintf("p/%s", model.SetResponseHeadersSecret): "response-headers",
				},
			},
			Spec: networkingv1.IngressSpec{
				TLS: []networkingv1.IngressTLS{{
					Hosts:      []string{"service.localhost.pomerium.io"},
					SecretName: "secret",
				}},
				Rules: []networkingv1.IngressRule{{
					Host: "service.localhost.pomerium.io",
					IngressRuleValue: networkingv1.IngressRuleValue{
						HTTP: &networkingv1.HTTPIngressRuleValue{
							Paths: []networkingv1.HTTPIngressPath{{
								Path:     "/a",
								PathType: &typePrefix,
								Backend: networkingv1.IngressBackend{
									Service: &networkingv1.IngressServiceBackend{
										Name: "service",
										Port: networkingv1.ServiceBackendPort{
											Name: "http",
										},
									},
								},
							}},
						},
					},
				}},
			},
		},
		EndpointSlices: map[types.NamespacedName][]*discoveryv1.EndpointSlice{
			{Name: "service", Namespace: "default"}: {testEndpointSlice([]string{"1.2.3.4"}, epPort("http", 80))},
		},
		Services: map[types.NamespacedName]*corev1.Service{
			{Name: "service", Namespace: "default"}: {
				ObjectMeta: metav1.ObjectMeta{
					Name:      "service",
					Namespace: "default",
				},
				Spec: corev1.ServiceSpec{
					Ports: []corev1.ServicePort{{
						Name:       "http",
						Protocol:   "TCP",
						Port:       80,
						TargetPort: intstr.IntOrString{IntVal: 80},
					}},
				},
				Status: corev1.ServiceStatus{},
			},
		},
		Secrets: map[types.NamespacedName]*corev1.Secret{
			{Name: "request-headers", Namespace: "default"}: {
				ObjectMeta: metav1.ObjectMeta{
					Name:      "request-headers",
					Namespace: "default",
				},
				StringData: map[string]string{
					"header1": "value 1",
					"header2": "value 2",
				},
				Type: corev1.SecretTypeOpaque,
			},
			{Name: "response-headers", Namespace: "default"}: {
				ObjectMeta: metav1.ObjectMeta{
					Name:      "response-headers",
					Namespace: "default",
				},
				StringData: map[string]string{
					"header3": "value 3",
					"header4": "value 4",
				},
				Type: corev1.SecretTypeOpaque,
			},
		},
	}

	cfg := new(pb.Config)
	require.NoError(t, upsertRoutes(context.Background(), cfg, ic))
	routes, err := routeList(cfg.Routes).toMap()
	require.NoError(t, err)
	route := routes[routeID{
		Name:      "ingress",
		Namespace: "default",
		Path:      "/a",
		Host:      "service.localhost.pomerium.io",
	}]
	require.NotNil(t, route, "route not found in %v", routes)
}

func TestKubernetesToken(t *testing.T) {
	typePrefix := networkingv1.PathTypePrefix
	ic := &model.IngressConfig{
		AnnotationPrefix: "p",
		Ingress: &networkingv1.Ingress{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "ingress",
				Namespace: "default",
				Annotations: map[string]string{
					fmt.Sprintf("p/%s", model.KubernetesServiceAccountTokenSecret): "k8s-token",
				},
			},
			Spec: networkingv1.IngressSpec{
				TLS: []networkingv1.IngressTLS{{
					Hosts:      []string{"service.localhost.pomerium.io"},
					SecretName: "secret",
				}},
				Rules: []networkingv1.IngressRule{{
					Host: "service.localhost.pomerium.io",
					IngressRuleValue: networkingv1.IngressRuleValue{
						HTTP: &networkingv1.HTTPIngressRuleValue{
							Paths: []networkingv1.HTTPIngressPath{{
								Path:     "/a",
								PathType: &typePrefix,
								Backend: networkingv1.IngressBackend{
									Service: &networkingv1.IngressServiceBackend{
										Name: "service",
										Port: networkingv1.ServiceBackendPort{
											Name: "http",
										},
									},
								},
							}},
						},
					},
				}},
			},
		},
		EndpointSlices: map[types.NamespacedName][]*discoveryv1.EndpointSlice{
			{Name: "service", Namespace: "default"}: {testEndpointSlice([]string{"1.2.3.4"}, epPort("http", 80))},
		},
		Services: map[types.NamespacedName]*corev1.Service{
			{Name: "service", Namespace: "default"}: {
				ObjectMeta: metav1.ObjectMeta{
					Name:      "service",
					Namespace: "default",
				},
				Spec: corev1.ServiceSpec{
					Ports: []corev1.ServicePort{{
						Name:       "http",
						Protocol:   "TCP",
						Port:       80,
						TargetPort: intstr.IntOrString{IntVal: 80},
					}},
				},
				Status: corev1.ServiceStatus{},
			},
		},
		Secrets: map[types.NamespacedName]*corev1.Secret{
			{Name: "k8s-token", Namespace: "default"}: {
				Data: map[string][]byte{
					model.KubernetesServiceAccountTokenSecretKey: []byte("123456"),
				},
				Type: corev1.SecretTypeServiceAccountToken,
			},
		},
	}

	cfg := new(pb.Config)
	ctx := context.Background()
	require.NoError(t, upsertRoutes(ctx, cfg, ic))
	routes, err := routeList(cfg.Routes).toMap()
	require.NoError(t, err)
	route := routes[routeID{
		Name:      "ingress",
		Namespace: "default",
		Path:      "/a",
		Host:      "service.localhost.pomerium.io",
	}]
	require.NotNil(t, route, "route not found in %v", routes)
	require.NoError(t, validate(ctx, cfg, "test"))
}

func TestSSHUpstream(t *testing.T) {
	irv := networkingv1.IngressRuleValue{
		HTTP: &networkingv1.HTTPIngressRuleValue{
			Paths: []networkingv1.HTTPIngressPath{{
				PathType: new(networkingv1.PathTypeImplementationSpecific),
				Backend: networkingv1.IngressBackend{
					Service: &networkingv1.IngressServiceBackend{
						Name: "example-svc",
						Port: networkingv1.ServiceBackendPort{
							Number: 22,
						},
					},
				},
			}},
		},
	}
	ic := model.IngressConfig{
		AnnotationPrefix: "p",
		Ingress: &networkingv1.Ingress{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "ingress",
				Namespace: "default",
				Annotations: map[string]string{
					"p/ssh_upstream": "true",
				},
			},
			Spec: networkingv1.IngressSpec{
				Rules: []networkingv1.IngressRule{{
					Host:             "my-ssh-route",
					IngressRuleValue: irv,
				}},
			},
		},
		Services: map[types.NamespacedName]*corev1.Service{
			{Name: "example-svc", Namespace: "default"}: {},
		},
	}

	t.Run("ok", func(t *testing.T) {
		routes, err := ingressToRoutes(t.Context(), &ic)
		require.NoError(t, err)

		require.Len(t, routes, 1)
		assert.Equal(t, "ssh://my-ssh-route", routes[0].From)
		assert.Equal(t, []string{"ssh://example-svc.default.svc.cluster.local:22"}, routes[0].To)
	})
	t.Run("bad path type", func(t *testing.T) {
		ic := ic
		ic.Ingress = ic.Ingress.DeepCopy()
		ic.Ingress.Spec.Rules[0].HTTP.Paths[0].PathType = new(networkingv1.PathTypeExact)

		_, err := ingressToRoutes(t.Context(), &ic)
		assert.ErrorContains(t, err, "ssh services must have ImplementationSpecific path type")
	})
	t.Run("non-empty path", func(t *testing.T) {
		ic := ic
		ic.Ingress = ic.Ingress.DeepCopy()
		ic.Ingress.Spec.Rules[0].HTTP.Paths[0].Path = "/some/path"

		_, err := ingressToRoutes(t.Context(), &ic)
		assert.ErrorContains(t, err, "ssh services must not specify path, got /some/path")
	})
}

func TestTCPUpstream(t *testing.T) {
	typePrefix := networkingv1.PathTypePrefix
	typeImpSpec := networkingv1.PathTypeImplementationSpecific

	base := model.IngressConfig{
		AnnotationPrefix: "p",
		Ingress: &networkingv1.Ingress{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "ingress",
				Namespace: "default",
			},
			Spec: networkingv1.IngressSpec{
				Rules: []networkingv1.IngressRule{{
					Host: "service.localhost.pomerium.io",
					IngressRuleValue: networkingv1.IngressRuleValue{
						HTTP: &networkingv1.HTTPIngressRuleValue{},
					},
				}},
			},
		},
		EndpointSlices: map[types.NamespacedName][]*discoveryv1.EndpointSlice{
			{Name: "service", Namespace: "default"}: {testEndpointSlice([]string{"1.2.3.4"}, epPort("app", 12345))},
		},
		Services: map[types.NamespacedName]*corev1.Service{
			{Name: "service", Namespace: "default"}: {
				ObjectMeta: metav1.ObjectMeta{
					Name:      "service",
					Namespace: "default",
				},
				Spec: corev1.ServiceSpec{
					Ports: []corev1.ServicePort{{
						Name:       "app",
						Protocol:   "TCP",
						Port:       12345,
						TargetPort: intstr.IntOrString{IntVal: 12345},
					}},
				},
				Status: corev1.ServiceStatus{},
			},
		},
	}

	backend := networkingv1.IngressBackend{
		Service: &networkingv1.IngressServiceBackend{
			Name: "service",
			Port: networkingv1.ServiceBackendPort{Name: "app"},
		},
	}

	for _, tc := range []struct {
		name        string
		annotations map[string]string
		paths       []networkingv1.HTTPIngressPath
		expectError bool
	}{
		{"invalid path/type", map[string]string{
			fmt.Sprintf("p/%s", model.TCPUpstream): "true",
		}, []networkingv1.HTTPIngressPath{{
			Path:     "/",
			PathType: &typePrefix,
			Backend:  backend,
		}}, true},
		{"invalid path/type", map[string]string{
			fmt.Sprintf("p/%s", model.TCPUpstream): "true",
		}, []networkingv1.HTTPIngressPath{{
			PathType: &typeImpSpec,
			Backend:  backend,
		}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ic := base
			ic.Annotations = tc.annotations
			ic.Spec.Rules[0].HTTP.Paths = tc.paths

			cfg := new(pb.Config)
			err := upsertRoutes(context.Background(), cfg, &ic)
			if tc.expectError {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			routes, err := routeList(cfg.Routes).toMap()
			require.NoError(t, err)
			route := routes[routeID{
				Name:      "ingress",
				Namespace: "default",
				Path:      tc.paths[0].Path,
				Host:      "service.localhost.pomerium.io",
			}]
			require.NotNil(t, route, "route not found in %v", routes)
			assert.Equal(t, []string{
				"tcp://1.2.3.4:12345",
			}, route.To)
			assert.Equal(t, "tcp+https://service.localhost.pomerium.io:12345", route.From)
		})
	}
}

func TestExternalService(t *testing.T) {
	makeRoute := func(_ *testing.T, secure bool) (*pb.Route, error) {
		typePrefix := networkingv1.PathTypePrefix
		ic := &model.IngressConfig{
			AnnotationPrefix: "p",
			Ingress: &networkingv1.Ingress{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "ingress",
					Namespace: "default",
				},
				Spec: networkingv1.IngressSpec{
					TLS: []networkingv1.IngressTLS{{
						Hosts:      []string{"service.localhost.pomerium.io"},
						SecretName: "secret",
					}},
					Rules: []networkingv1.IngressRule{{
						Host: "service.localhost.pomerium.io",
						IngressRuleValue: networkingv1.IngressRuleValue{
							HTTP: &networkingv1.HTTPIngressRuleValue{
								Paths: []networkingv1.HTTPIngressPath{{
									Path:     "/a",
									PathType: &typePrefix,
									Backend: networkingv1.IngressBackend{
										Service: &networkingv1.IngressServiceBackend{
											Name: "service",
											Port: networkingv1.ServiceBackendPort{
												Name: "app",
											},
										},
									},
								}},
							},
						},
					}},
				},
			},
			Services: map[types.NamespacedName]*corev1.Service{
				{Name: "service", Namespace: "default"}: {
					ObjectMeta: metav1.ObjectMeta{
						Name:      "service",
						Namespace: "default",
					},
					Spec: corev1.ServiceSpec{
						Type:         corev1.ServiceTypeExternalName,
						ExternalName: "service.external.com",
						Ports: []corev1.ServicePort{{
							Name:     "app",
							Protocol: "TCP",
							Port:     9999,
						}},
					},
				},
			},
		}
		if secure {
			ic.Ingress.Annotations = map[string]string{fmt.Sprintf("p/%s", model.SecureUpstream): "true"}
		}

		cfg := new(pb.Config)
		if err := upsertRoutes(context.Background(), cfg, ic); err != nil {
			return nil, fmt.Errorf("upsert routes: %w", err)
		}
		routes, err := routeList(cfg.Routes).toMap()
		if err != nil {
			return nil, err
		}
		return routes[routeID{
			Name:      "ingress",
			Namespace: "default",
			Path:      "/a",
			Host:      "service.localhost.pomerium.io",
		}], nil
	}

	for _, tc := range []struct {
		secure    bool
		expectURL string
	}{
		{
			secure:    false,
			expectURL: "http://service.external.com:9999",
		},
		{
			secure:    true,
			expectURL: "https://service.external.com:9999",
		},
	} {
		t.Run(fmt.Sprintf("%+v", tc), func(t *testing.T) {
			route, err := makeRoute(t, tc.secure)
			require.NoError(t, err)
			require.Equal(t, []string{tc.expectURL}, route.To)
		})
	}
}

func TestDefaultBackendService(t *testing.T) {
	typePrefix := networkingv1.PathTypePrefix
	typeExact := networkingv1.PathTypeExact
	icTemplate := func() *model.IngressConfig {
		return &model.IngressConfig{
			AnnotationPrefix: "p",
			Ingress: &networkingv1.Ingress{
				ObjectMeta: metav1.ObjectMeta{Name: "ingress", Namespace: "default"},
				Spec: networkingv1.IngressSpec{
					TLS: []networkingv1.IngressTLS{{
						Hosts:      []string{"service.localhost.pomerium.io"},
						SecretName: "secret",
					}},
					DefaultBackend: &networkingv1.IngressBackend{
						Service: &networkingv1.IngressServiceBackend{
							Name: "service",
							Port: networkingv1.ServiceBackendPort{
								Name: "app",
							},
						},
					},
				},
			},
			Services: map[types.NamespacedName]*corev1.Service{
				{Name: "service", Namespace: "default"}: {
					ObjectMeta: metav1.ObjectMeta{
						Name:      "service",
						Namespace: "default",
					},
					Spec: corev1.ServiceSpec{
						Type:         corev1.ServiceTypeExternalName,
						ExternalName: "service.external.com",
						Ports: []corev1.ServicePort{{
							Name:     "app",
							Protocol: "TCP",
							Port:     9999,
						}},
					},
				},
			},
		}
	}

	t.Run("just default backend", func(t *testing.T) {
		ic := icTemplate()
		cfg := new(pb.Config)
		t.Log(protojson.Format(cfg))
		require.NoError(t, upsertRoutes(context.Background(), cfg, ic))
		require.Len(t, cfg.Routes, 1)
		assert.Equal(t, "/", cfg.Routes[0].Prefix)
	})

	t.Run("default backend and rule", func(t *testing.T) {
		ic := icTemplate()
		ic.Spec.Rules = []networkingv1.IngressRule{{
			Host: "service.localhost.pomerium.io",
			IngressRuleValue: networkingv1.IngressRuleValue{
				HTTP: &networkingv1.HTTPIngressRuleValue{
					Paths: []networkingv1.HTTPIngressPath{{
						Path:     "/two",
						PathType: &typeExact,
						Backend:  *ic.Spec.DefaultBackend,
					}, {
						Path:     "/one",
						PathType: &typePrefix,
						Backend:  *ic.Spec.DefaultBackend,
					}},
				},
			},
		}}
		cfg := new(pb.Config)
		require.NoError(t, upsertRoutes(context.Background(), cfg, ic))
		sort.Sort(routeList(cfg.Routes))
		require.Len(t, cfg.Routes, 3)
		assert.Equal(t, "/", cfg.Routes[2].Prefix, protojson.Format(cfg))
	})
}

func TestRegexPath(t *testing.T) {
	pathType := networkingv1.PathTypeImplementationSpecific
	ic := &model.IngressConfig{
		AnnotationPrefix: "p",
		Ingress: &networkingv1.Ingress{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "ingress",
				Namespace: "default",
				Annotations: map[string]string{
					fmt.Sprintf("p/%s", model.PathRegex): "true",
				},
			},
			Spec: networkingv1.IngressSpec{
				TLS: []networkingv1.IngressTLS{{
					Hosts:      []string{"service.localhost.pomerium.io"},
					SecretName: "secret",
				}},
				Rules: []networkingv1.IngressRule{{
					Host: "service.localhost.pomerium.io",
					IngressRuleValue: networkingv1.IngressRuleValue{
						HTTP: &networkingv1.HTTPIngressRuleValue{
							Paths: []networkingv1.HTTPIngressPath{{
								Path:     "^/(admin|superuser)/.*$",
								PathType: &pathType,
								Backend: networkingv1.IngressBackend{
									Service: &networkingv1.IngressServiceBackend{
										Name: "service",
										Port: networkingv1.ServiceBackendPort{
											Name: "http",
										},
									},
								},
							}},
						},
					},
				}},
			},
		},
		Services: map[types.NamespacedName]*corev1.Service{
			{Name: "service", Namespace: "default"}: {
				ObjectMeta: metav1.ObjectMeta{
					Name:      "service",
					Namespace: "default",
				},
				Spec: corev1.ServiceSpec{
					Ports: []corev1.ServicePort{{
						Name:       "http",
						Protocol:   "TCP",
						Port:       80,
						TargetPort: intstr.IntOrString{IntVal: 80},
					}},
				},
				Status: corev1.ServiceStatus{},
			},
		},
	}

	cfg := new(pb.Config)
	require.NoError(t, upsertRoutes(context.Background(), cfg, ic))
	routes, err := routeList(cfg.Routes).toMap()
	require.NoError(t, err)
	route := routes[routeID{
		Name:      "ingress",
		Namespace: "default",
		Path:      "^/(admin|superuser)/.*$",
		Host:      "service.localhost.pomerium.io",
	}]
	require.NotNil(t, route)
	assert.Equal(t, "^/(admin|superuser)/.*$", route.Regex, "regex")
	assert.Empty(t, route.Prefix, "prefix")
	assert.Empty(t, route.Path, "path")
}

func TestUseServiceProxy(t *testing.T) {
	pathTypePrefix := networkingv1.PathTypePrefix
	ic := &model.IngressConfig{
		AnnotationPrefix: "p",
		Ingress: &networkingv1.Ingress{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "ingress",
				Namespace: "default",
				Annotations: map[string]string{
					fmt.Sprintf("p/%s", model.UseServiceProxy): "true",
				},
			},
			Spec: networkingv1.IngressSpec{
				TLS: []networkingv1.IngressTLS{{
					Hosts:      []string{"service.localhost.pomerium.io"},
					SecretName: "secret",
				}},
				Rules: []networkingv1.IngressRule{{
					Host: "service.localhost.pomerium.io",
					IngressRuleValue: networkingv1.IngressRuleValue{
						HTTP: &networkingv1.HTTPIngressRuleValue{
							Paths: []networkingv1.HTTPIngressPath{{
								Path:     "/a",
								PathType: &pathTypePrefix,
								Backend: networkingv1.IngressBackend{
									Service: &networkingv1.IngressServiceBackend{
										Name: "service",
										Port: networkingv1.ServiceBackendPort{
											Name: "http",
										},
									},
								},
							}},
						},
					},
				}},
			},
		},
		EndpointSlices: map[types.NamespacedName][]*discoveryv1.EndpointSlice{
			{Name: "service", Namespace: "default"}: {testEndpointSlice([]string{"1.2.3.4"}, epPort("", 80))},
		},
		Services: map[types.NamespacedName]*corev1.Service{
			{Name: "service", Namespace: "default"}: {
				ObjectMeta: metav1.ObjectMeta{
					Name:      "service",
					Namespace: "default",
				},
				Spec: corev1.ServiceSpec{
					Ports: []corev1.ServicePort{{
						Name:       "http",
						Protocol:   "TCP",
						Port:       80,
						TargetPort: intstr.IntOrString{IntVal: 80},
					}},
				},
				Status: corev1.ServiceStatus{},
			},
		},
	}

	cfg := new(pb.Config)
	require.NoError(t, upsertRoutes(context.Background(), cfg, ic))
	routes, err := routeList(cfg.Routes).toMap()
	require.NoError(t, err)
	route := routes[routeID{
		Name:      "ingress",
		Namespace: "default",
		Path:      "/a",
		Host:      "service.localhost.pomerium.io",
	}]
	require.NotNil(t, route, "route not found in %v", routes)
	require.Equal(t, []string{
		"http://service.default.svc.cluster.local:80",
	}, route.To)
}

func TestSortRoutes(t *testing.T) {
	r1 := &pb.Route{
		Name: proto.String("route1"),
		From: "http://a.example.com",
	}
	r2 := &pb.Route{
		Name: proto.String("route2"),
		From: "http://b.example.com",
		Path: "/path/a",
	}
	r3 := &pb.Route{
		Name: proto.String("route3"),
		From: "http://b.example.com",
		Path: "/path",
	}
	r4 := &pb.Route{
		Name:  proto.String("route4"),
		From:  "http://b.example.com",
		Regex: "REGEX/A",
	}
	r5 := &pb.Route{
		Name:  proto.String("route5"),
		From:  "http://b.example.com",
		Regex: "REGEX",
	}
	r6 := &pb.Route{
		Name:   proto.String("route6"),
		From:   "http://b.example.com",
		Prefix: "/prefix/a/",
	}
	r7 := &pb.Route{
		Name:   proto.String("route7"),
		From:   "http://b.example.com",
		Prefix: "/prefix/",
	}

	random := rand.New(rand.NewSource(0))

	for i := 0; i < 10; i++ {
		routes := routeList{r1, r2, r3, r4, r5, r6, r7}
		shuffleRoutes(random, routes)

		sort.Sort(routes)
		assert.Empty(t, cmp.Diff(routeList{r1, r2, r3, r4, r5, r6, r7}, routes, protocmp.Transform()))
	}
}

func shuffleRoutes(random *rand.Rand, routes []*pb.Route) {
	for i := range routes {
		j := random.Intn(i + 1)
		routes[i], routes[j] = routes[j], routes[i]
	}
}

// TestServicePortsAndEndpoints checks that only correct Endpoints would be selected for a Service
// https://github.com/pomerium/ingress-controller/issues/157
// - if there's just one port defined for the service, it may be defined in numerical form
// - if there are multiple, then name is required, that would be repeated in the endpoints
func TestServicePortsAndEndpoints(t *testing.T) {
	for _, tc := range []struct {
		name           string
		ingressPort    networkingv1.ServiceBackendPort
		svcPorts       []corev1.ServicePort
		endpointSlices []*discoveryv1.EndpointSlice
		expectTO       []string
		expectError    bool
	}{
		{
			"unnamed port",
			networkingv1.ServiceBackendPort{Number: 8080},
			[]corev1.ServicePort{{
				Port:       8080,
				TargetPort: intstr.IntOrString{IntVal: 80},
			}},
			[]*discoveryv1.EndpointSlice{testEndpointSlice([]string{"1.2.3.4"}, epPort("", 80))},
			[]string{
				"http://1.2.3.4:80",
			},
			false,
		},
		{
			"named port",
			networkingv1.ServiceBackendPort{Name: "http"},
			[]corev1.ServicePort{{
				Name:       "http",
				Port:       8000,
				TargetPort: intstr.IntOrString{IntVal: 80},
			}},
			[]*discoveryv1.EndpointSlice{testEndpointSlice([]string{"1.2.3.4"}, epPort("http", 80))},
			[]string{
				"http://1.2.3.4:80",
			},
			false,
		},
		{
			"named port and named target port",
			networkingv1.ServiceBackendPort{Name: "http"},
			[]corev1.ServicePort{{
				Name:       "http",
				Port:       8000,
				TargetPort: intstr.IntOrString{StrVal: "grafana-http", Type: intstr.String},
			}},
			[]*discoveryv1.EndpointSlice{testEndpointSlice([]string{"1.2.3.4"}, epPort("http", 80))},
			[]string{
				"http://1.2.3.4:80",
			},
			false,
		},
		{
			"unnamed port and named target port",
			networkingv1.ServiceBackendPort{Number: 80},
			[]corev1.ServicePort{{
				Port:       80,
				TargetPort: intstr.IntOrString{StrVal: "backend-http", Type: intstr.String},
			}},
			[]*discoveryv1.EndpointSlice{testEndpointSlice([]string{"192.0.2.1"}, epPort("", 8080))},
			// The EndpointSlice port carries the name of the Service port (here
			// empty), so it can be matched even though the targetPort is named.
			[]string{
				"http://192.0.2.1:8080",
			},
			false,
		},
		{
			"numeric port of a multi-port service with a named target port",
			networkingv1.ServiceBackendPort{Number: 80},
			[]corev1.ServicePort{{
				Name:       "web",
				Port:       80,
				TargetPort: intstr.IntOrString{StrVal: "web-http", Type: intstr.String},
			}, {
				Name:       "metrics",
				Port:       81,
				TargetPort: intstr.IntOrString{IntVal: 8080},
			}},
			[]*discoveryv1.EndpointSlice{testEndpointSlice([]string{"1.2.3.4"}, epPort("web", 3000), epPort("metrics", 8080))},
			[]string{
				"http://1.2.3.4:3000",
			},
			false,
		},
		{
			"numeric port not defined on the service",
			networkingv1.ServiceBackendPort{Number: 9999},
			[]corev1.ServicePort{{
				Port:       80,
				TargetPort: intstr.IntOrString{IntVal: 8080},
			}},
			[]*discoveryv1.EndpointSlice{testEndpointSlice([]string{"1.2.3.4"}, epPort("", 8080))},
			[]string{
				"http://service.default.svc.cluster.local:9999",
			},
			false,
		},
		{
			"multiple IPs",
			networkingv1.ServiceBackendPort{Name: "http"},
			[]corev1.ServicePort{{
				Name:       "http",
				Port:       8000,
				TargetPort: intstr.IntOrString{IntVal: 80},
			}},
			[]*discoveryv1.EndpointSlice{testEndpointSlice([]string{"1.2.3.4", "1.2.3.5"}, epPort("http", 80))},
			[]string{
				"http://1.2.3.4:80",
				"http://1.2.3.5:80",
			},
			false,
		},
		{
			"multiple services",
			networkingv1.ServiceBackendPort{Name: "http"},
			[]corev1.ServicePort{{
				Name:       "http",
				Port:       8000,
				TargetPort: intstr.IntOrString{IntVal: 80},
			}, {
				Name:       "metrics",
				Port:       9090,
				TargetPort: intstr.IntOrString{IntVal: 8090},
			}},
			[]*discoveryv1.EndpointSlice{testEndpointSlice([]string{"1.2.3.4", "1.2.3.5"}, epPort("metrics", 8090), epPort("http", 80))},
			[]string{
				"http://1.2.3.4:80",
				"http://1.2.3.5:80",
			},
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pathTypePrefix := networkingv1.PathTypePrefix
			ic := &model.IngressConfig{
				AnnotationPrefix: "p",
				Ingress: &networkingv1.Ingress{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "ingress",
						Namespace: "default",
					},
					Spec: networkingv1.IngressSpec{
						TLS: []networkingv1.IngressTLS{{
							Hosts:      []string{"service.localhost.pomerium.io"},
							SecretName: "secret",
						}},
						Rules: []networkingv1.IngressRule{{
							Host: "service.localhost.pomerium.io",
							IngressRuleValue: networkingv1.IngressRuleValue{
								HTTP: &networkingv1.HTTPIngressRuleValue{
									Paths: []networkingv1.HTTPIngressPath{{
										Path:     "/a",
										PathType: &pathTypePrefix,
										Backend: networkingv1.IngressBackend{
											Service: &networkingv1.IngressServiceBackend{
												Name: "service",
												Port: tc.ingressPort,
											},
										},
									}},
								},
							},
						}},
					},
				},
				EndpointSlices: map[types.NamespacedName][]*discoveryv1.EndpointSlice{
					{Name: "service", Namespace: "default"}: tc.endpointSlices,
				},
				Services: map[types.NamespacedName]*corev1.Service{
					{Name: "service", Namespace: "default"}: {
						ObjectMeta: metav1.ObjectMeta{
							Name:      "service",
							Namespace: "default",
						},
						Spec: corev1.ServiceSpec{
							Ports: tc.svcPorts,
						},
						Status: corev1.ServiceStatus{},
					},
				},
			}

			cfg := new(pb.Config)
			require.NoError(t, upsertRoutes(context.Background(), cfg, ic))
			routes, err := routeList(cfg.Routes).toMap()
			require.NoError(t, err)
			route := routes[routeID{
				Name:      "ingress",
				Namespace: "default",
				Path:      "/a",
				Host:      "service.localhost.pomerium.io",
			}]
			require.NotNil(t, route, "route not found in %v", routes)
			require.ElementsMatch(t, tc.expectTO, route.To)
			require.Empty(t, route.TlsServerName)
		})
	}
}

// TestEndpointsHTTPS verifies that endpoints would correctly set
// https://github.com/pomerium/ingress-controller/issues/164
func TestEndpointsHTTPS(t *testing.T) {
	for _, tc := range []struct {
		name                string
		ingressAnnotations  map[string]string
		ingressPort         networkingv1.ServiceBackendPort
		svcPorts            []corev1.ServicePort
		endpointSlices      []*discoveryv1.EndpointSlice
		expectTO            []string
		expectTLSServerName string
	}{
		{
			"HTTPS multiple IPs - no annotations",
			map[string]string{
				fmt.Sprintf("p/%s", model.SecureUpstream): "true",
			},
			networkingv1.ServiceBackendPort{Name: "https"},
			[]corev1.ServicePort{{
				Name:       "https",
				Port:       443,
				TargetPort: intstr.IntOrString{IntVal: 443},
			}},
			[]*discoveryv1.EndpointSlice{testEndpointSlice([]string{"1.2.3.4", "1.2.3.5"}, epPort("https", 443))},
			[]string{
				"https://1.2.3.4:443",
				"https://1.2.3.5:443",
			},
			"service.default.svc.cluster.local",
		},
		{
			"HTTPS multiple IPs - override",
			map[string]string{
				fmt.Sprintf("p/%s", model.SecureUpstream): "true",
				fmt.Sprintf("p/%s", model.TLSServerName):  "custom-service.default.svc.cluster.local",
			},
			networkingv1.ServiceBackendPort{Name: "https"},
			[]corev1.ServicePort{{
				Name:       "https",
				Port:       443,
				TargetPort: intstr.IntOrString{IntVal: 443},
			}},
			[]*discoveryv1.EndpointSlice{testEndpointSlice([]string{"1.2.3.4", "1.2.3.5"}, epPort("https", 443))},
			[]string{
				"https://1.2.3.4:443",
				"https://1.2.3.5:443",
			},
			"custom-service.default.svc.cluster.local",
		},
		{
			"HTTPS use service proxy",
			map[string]string{
				fmt.Sprintf("p/%s", model.SecureUpstream):  "true",
				fmt.Sprintf("p/%s", model.UseServiceProxy): "true",
			},
			networkingv1.ServiceBackendPort{Name: "https"},
			[]corev1.ServicePort{{
				Name:       "https",
				Port:       443,
				TargetPort: intstr.IntOrString{IntVal: 443},
			}},
			[]*discoveryv1.EndpointSlice{testEndpointSlice([]string{"1.2.3.4", "1.2.3.5"}, epPort("https", 443))},
			[]string{
				"https://service.default.svc.cluster.local:443",
			},
			"",
		},
		{
			"H2C multiple IPs",
			map[string]string{
				fmt.Sprintf("p/%s", model.H2CUpstream): "true",
			},
			networkingv1.ServiceBackendPort{Name: "grpc"},
			[]corev1.ServicePort{{
				Name:       "grpc",
				Port:       9090,
				TargetPort: intstr.IntOrString{IntVal: 9090},
			}},
			[]*discoveryv1.EndpointSlice{testEndpointSlice([]string{"1.2.3.4", "1.2.3.5"}, epPort("grpc", 9090))},
			[]string{
				"h2c://1.2.3.4:9090",
				"h2c://1.2.3.5:9090",
			},
			"",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pathTypePrefix := networkingv1.PathTypePrefix
			ic := &model.IngressConfig{
				AnnotationPrefix: "p",
				Ingress: &networkingv1.Ingress{
					ObjectMeta: metav1.ObjectMeta{
						Name:        "ingress",
						Namespace:   "default",
						Annotations: tc.ingressAnnotations,
					},
					Spec: networkingv1.IngressSpec{
						TLS: []networkingv1.IngressTLS{{
							Hosts:      []string{"service.localhost.pomerium.io"},
							SecretName: "secret",
						}},
						Rules: []networkingv1.IngressRule{{
							Host: "service.localhost.pomerium.io",
							IngressRuleValue: networkingv1.IngressRuleValue{
								HTTP: &networkingv1.HTTPIngressRuleValue{
									Paths: []networkingv1.HTTPIngressPath{{
										Path:     "/a",
										PathType: &pathTypePrefix,
										Backend: networkingv1.IngressBackend{
											Service: &networkingv1.IngressServiceBackend{
												Name: "service",
												Port: tc.ingressPort,
											},
										},
									}},
								},
							},
						}},
					},
				},
				EndpointSlices: map[types.NamespacedName][]*discoveryv1.EndpointSlice{
					{Name: "service", Namespace: "default"}: tc.endpointSlices,
				},
				Services: map[types.NamespacedName]*corev1.Service{
					{Name: "service", Namespace: "default"}: {
						ObjectMeta: metav1.ObjectMeta{
							Name:      "service",
							Namespace: "default",
						},
						Spec: corev1.ServiceSpec{
							Ports: tc.svcPorts,
						},
						Status: corev1.ServiceStatus{},
					},
				},
			}

			cfg := new(pb.Config)
			require.NoError(t, upsertRoutes(context.Background(), cfg, ic))
			routes, err := routeList(cfg.Routes).toMap()
			require.NoError(t, err)
			route := routes[routeID{
				Name:      "ingress",
				Namespace: "default",
				Path:      "/a",
				Host:      "service.localhost.pomerium.io",
			}]
			require.NotNil(t, route, "route not found in %v", routes)
			require.ElementsMatch(t, tc.expectTO, route.To)
			require.Equal(t, tc.expectTLSServerName, route.TlsServerName)
		})
	}
}

func TestH2CUpstreamConflicts(t *testing.T) {
	for _, s := range upstreamSchemes {
		if s.annotation == model.H2CUpstream {
			continue
		}
		t.Run(s.annotation, func(t *testing.T) {
			ic := &model.IngressConfig{
				AnnotationPrefix: "p",
				Ingress: &networkingv1.Ingress{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "ingress",
						Namespace: "default",
						Annotations: map[string]string{
							fmt.Sprintf("p/%s", model.H2CUpstream): "true",
							fmt.Sprintf("p/%s", s.annotation):      "true",
						},
					},
				},
			}
			_, err := ingressToRoutes(t.Context(), ic)
			assert.ErrorContains(t, err, fmt.Sprintf("p/%s and p/%s are mutually exclusive", model.H2CUpstream, s.annotation))
		})
	}
}

func TestEmptyHostRoute(t *testing.T) {
	pathTypePrefix := networkingv1.PathTypePrefix
	ic := &model.IngressConfig{
		AnnotationPrefix: "p",
		Ingress: &networkingv1.Ingress{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "ingress",
				Namespace: "default",
				Annotations: map[string]string{
					fmt.Sprintf("p/%s", model.SubtleAllowEmptyHost): "true",
				},
			},
			Spec: networkingv1.IngressSpec{
				Rules: []networkingv1.IngressRule{
					{
						Host: "",
						IngressRuleValue: networkingv1.IngressRuleValue{
							HTTP: &networkingv1.HTTPIngressRuleValue{
								Paths: []networkingv1.HTTPIngressPath{
									{
										Path:     "/foo",
										PathType: &pathTypePrefix,
										Backend: networkingv1.IngressBackend{
											Service: &networkingv1.IngressServiceBackend{
												Name: "service",
												Port: networkingv1.ServiceBackendPort{
													Name: "http",
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		EndpointSlices: map[types.NamespacedName][]*discoveryv1.EndpointSlice{
			{Name: "service", Namespace: "default"}: {testEndpointSlice([]string{"1.2.3.4"}, epPort("http", 80))},
		},
		Services: map[types.NamespacedName]*corev1.Service{
			{Name: "service", Namespace: "default"}: {
				ObjectMeta: metav1.ObjectMeta{
					Name:      "service",
					Namespace: "default",
				},
				Spec: corev1.ServiceSpec{
					Ports: []corev1.ServicePort{
						{
							Name:       "http",
							Protocol:   corev1.ProtocolTCP,
							Port:       80,
							TargetPort: intstr.FromInt(80),
						},
					},
				},
			},
		},
	}

	var config pb.Config
	require.NoError(t, upsertRoutes(context.Background(), &config, ic))
	routes, err := routeList(config.Routes).toMap()
	require.NoError(t, err)
	route := routes[routeID{
		Name:      "ingress",
		Namespace: "default",
		Host:      "*",
		Path:      "/foo",
	}]
	require.NotNil(t, route, "route not found in %v", routes)
	require.Equal(t, "https://*", route.From)

	clear(ic.Annotations)

	require.ErrorContains(t, upsertRoutes(context.Background(), &config, ic),
		"ingress rule has empty host")
}

func TestCustomRouteName(t *testing.T) {
	typePrefix := networkingv1.PathTypePrefix
	ic := &model.IngressConfig{
		AnnotationPrefix: "ingress.pomerium.io",
		Ingress: &networkingv1.Ingress{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-ingress",
				Namespace: "default",
				Annotations: map[string]string{
					"ingress.pomerium.io/name": "My Custom Route Name",
				},
			},
			Spec: networkingv1.IngressSpec{
				TLS: []networkingv1.IngressTLS{{
					Hosts:      []string{"service.localhost.pomerium.io"},
					SecretName: "secret",
				}},
				Rules: []networkingv1.IngressRule{{
					Host: "service.localhost.pomerium.io",
					IngressRuleValue: networkingv1.IngressRuleValue{
						HTTP: &networkingv1.HTTPIngressRuleValue{
							Paths: []networkingv1.HTTPIngressPath{{
								Path:     "/",
								PathType: &typePrefix,
								Backend: networkingv1.IngressBackend{
									Service: &networkingv1.IngressServiceBackend{
										Name: "service",
										Port: networkingv1.ServiceBackendPort{
											Name: "http",
										},
									},
								},
							}},
						},
					},
				}},
			},
		},
		Secrets: map[types.NamespacedName]*corev1.Secret{
			{Name: "secret", Namespace: "default"}: {
				ObjectMeta: metav1.ObjectMeta{
					Name:      "secret",
					Namespace: "default",
				},
				Type: corev1.SecretTypeTLS,
				Data: map[string][]byte{
					corev1.TLSCertKey:       []byte("cert"),
					corev1.TLSPrivateKeyKey: []byte("key"),
				},
			},
		},
		Services: map[types.NamespacedName]*corev1.Service{
			{Name: "service", Namespace: "default"}: {
				ObjectMeta: metav1.ObjectMeta{
					Name:      "service",
					Namespace: "default",
				},
				Spec: corev1.ServiceSpec{
					Ports: []corev1.ServicePort{{
						Name: "http",
						Port: 80,
					}},
				},
			},
		},
	}

	cfg := new(pb.Config)
	require.NoError(t, upsertRoutes(context.Background(), cfg, ic))
	routes, err := routeList(cfg.Routes).toMap()
	require.NoError(t, err)

	route := routes[routeID{
		Name:      "test-ingress",
		Namespace: "default",
		Path:      "/",
		Host:      "service.localhost.pomerium.io",
	}]
	require.NotNil(t, route)

	// The route should have the custom name from the annotation
	assert.Equal(t, "My Custom Route Name", route.GetName())

	// The envoy opts should have the unique slug for stats
	assert.Equal(t, proto.String("default-test-ingress-service-localhost-pomerium-io"), route.StatName)
}

// testEndpointSlice returns a ready EndpointSlice of the "service" Service in the "default" namespace.
func testEndpointSlice(addresses []string, ports ...discoveryv1.EndpointPort) *discoveryv1.EndpointSlice {
	return &discoveryv1.EndpointSlice{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "service-abcde",
			Namespace: "default",
			Labels:    map[string]string{discoveryv1.LabelServiceName: "service"},
		},
		AddressType: discoveryv1.AddressTypeIPv4,
		Endpoints:   []discoveryv1.Endpoint{{Addresses: addresses}},
		Ports:       ports,
	}
}

// epPort returns an EndpointSlice port, an empty name results in an unnamed port.
func epPort(name string, port int32) discoveryv1.EndpointPort {
	p := discoveryv1.EndpointPort{Port: &port}
	if name != "" {
		p.Name = &name
	}
	return p
}

func TestGetEndpointSliceHosts(t *testing.T) {
	boolPtr := func(b bool) *bool { return &b }
	svc := &corev1.Service{Spec: corev1.ServiceSpec{
		Ports: []corev1.ServicePort{{Name: "http", Port: 8000, TargetPort: intstr.IntOrString{IntVal: 80}}},
	}}
	port := networkingv1.ServiceBackendPort{Name: "http"}

	for _, tc := range []struct {
		name   string
		slices []*discoveryv1.EndpointSlice
		expect []string
	}{
		{"no slices", nil, nil},
		{
			"endpoints spread across multiple slices",
			[]*discoveryv1.EndpointSlice{
				testEndpointSlice([]string{"1.2.3.4"}, epPort("http", 80)),
				testEndpointSlice([]string{"1.2.3.5", "1.2.3.6"}, epPort("http", 80)),
			},
			[]string{"1.2.3.4:80", "1.2.3.5:80", "1.2.3.6:80"},
		},
		{
			"same endpoint in two slices is returned once",
			[]*discoveryv1.EndpointSlice{
				testEndpointSlice([]string{"1.2.3.4"}, epPort("http", 80)),
				testEndpointSlice([]string{"1.2.3.4"}, epPort("http", 80)),
			},
			[]string{"1.2.3.4:80"},
		},
		{
			"only ready endpoints are used, unknown readiness counts as ready",
			[]*discoveryv1.EndpointSlice{{
				AddressType: discoveryv1.AddressTypeIPv4,
				Endpoints: []discoveryv1.Endpoint{
					{Addresses: []string{"1.2.3.4"}, Conditions: discoveryv1.EndpointConditions{Ready: boolPtr(true)}},
					{Addresses: []string{"1.2.3.5"}, Conditions: discoveryv1.EndpointConditions{Ready: boolPtr(false)}},
					{Addresses: []string{"1.2.3.6"}},
				},
				Ports: []discoveryv1.EndpointPort{epPort("http", 80)},
			}},
			[]string{"1.2.3.4:80", "1.2.3.6:80"},
		},
		{
			"IPv6 addresses are bracketed",
			[]*discoveryv1.EndpointSlice{{
				AddressType: discoveryv1.AddressTypeIPv6,
				Endpoints:   []discoveryv1.Endpoint{{Addresses: []string{"2001:db8::1"}}},
				Ports:       []discoveryv1.EndpointPort{epPort("http", 80)},
			}},
			[]string{"[2001:db8::1]:80"},
		},
		{
			"FQDN slices are ignored",
			[]*discoveryv1.EndpointSlice{{
				AddressType: discoveryv1.AddressTypeFQDN,
				Endpoints:   []discoveryv1.Endpoint{{Addresses: []string{"example.com"}}},
				Ports:       []discoveryv1.EndpointPort{epPort("http", 80)},
			}},
			nil,
		},
		{
			"ports not matching are ignored",
			[]*discoveryv1.EndpointSlice{
				testEndpointSlice([]string{"1.2.3.4"}, epPort("metrics", 8090), discoveryv1.EndpointPort{}),
			},
			nil,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.ElementsMatch(t, tc.expect, getEndpointSliceHosts(port, svc, corev1.ProtocolTCP, tc.slices))
		})
	}
}

func TestGetEndpointSliceHostsDualStack(t *testing.T) {
	svcPorts := []corev1.ServicePort{{Name: "http", Port: 8000, TargetPort: intstr.IntOrString{IntVal: 80}}}
	port := networkingv1.ServiceBackendPort{Name: "http"}
	dualStackSlices := []*discoveryv1.EndpointSlice{
		{
			AddressType: discoveryv1.AddressTypeIPv4,
			Endpoints:   []discoveryv1.Endpoint{{Addresses: []string{"1.2.3.4"}}},
			Ports:       []discoveryv1.EndpointPort{epPort("http", 80)},
		},
		{
			AddressType: discoveryv1.AddressTypeIPv6,
			Endpoints:   []discoveryv1.Endpoint{{Addresses: []string{"2001:db8::1"}}},
			Ports:       []discoveryv1.EndpointPort{epPort("http", 80)},
		},
	}

	for _, tc := range []struct {
		name       string
		ipFamilies []corev1.IPFamily
		expect     []string
	}{
		{"IPv4 primary uses only IPv4 endpoints", []corev1.IPFamily{corev1.IPv4Protocol, corev1.IPv6Protocol}, []string{"1.2.3.4:80"}},
		{"IPv6 primary uses only IPv6 endpoints", []corev1.IPFamily{corev1.IPv6Protocol, corev1.IPv4Protocol}, []string{"[2001:db8::1]:80"}},
		{"unknown IP families use both", nil, []string{"1.2.3.4:80", "[2001:db8::1]:80"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := &corev1.Service{Spec: corev1.ServiceSpec{Ports: svcPorts, IPFamilies: tc.ipFamilies}}
			assert.ElementsMatch(t, tc.expect, getEndpointSliceHosts(port, svc, corev1.ProtocolTCP, dualStackSlices))
		})
	}
}

func TestGetEndpointSliceHostsProtocol(t *testing.T) {
	// a DNS-like Service exposing the same port number for TCP and UDP, with different targets
	svc := &corev1.Service{Spec: corev1.ServiceSpec{Ports: []corev1.ServicePort{
		{Name: "dns-tcp", Port: 53, Protocol: corev1.ProtocolTCP, TargetPort: intstr.FromString("dns-tcp")},
		{Name: "dns-udp", Port: 53, Protocol: corev1.ProtocolUDP, TargetPort: intstr.FromInt32(5353)},
	}}}
	tcp, udp := corev1.ProtocolTCP, corev1.ProtocolUDP
	tcpPort := epPort("dns-tcp", 1053)
	tcpPort.Protocol = &tcp
	udpPort := epPort("dns-udp", 5353)
	udpPort.Protocol = &udp
	endpointSlices := []*discoveryv1.EndpointSlice{testEndpointSlice([]string{"1.2.3.4"}, tcpPort, udpPort)}
	port := networkingv1.ServiceBackendPort{Number: 53}

	assert.Equal(t, []string{"1.2.3.4:1053"}, getEndpointSliceHosts(port, svc, corev1.ProtocolTCP, endpointSlices), "TCP upstream")
	assert.Equal(t, []string{"1.2.3.4:5353"}, getEndpointSliceHosts(port, svc, corev1.ProtocolUDP, endpointSlices), "UDP upstream")
	assert.Empty(t, getEndpointSliceHosts(port, svc, corev1.ProtocolSCTP, endpointSlices), "no Service port with that protocol")

	// a Service port without a protocol defaults to TCP
	svc.Spec.Ports = []corev1.ServicePort{{Name: "dns-tcp", Port: 53}}
	assert.Equal(t, []string{"1.2.3.4:1053"}, getEndpointSliceHosts(port, svc, corev1.ProtocolTCP, endpointSlices), "default protocol")
}
