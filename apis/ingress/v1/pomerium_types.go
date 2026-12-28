/*
Copyright 2021.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// IdentityProvider for single-sign-on authentication and user identity details by integrating with your downstream Identity Provider (IdP) of choice.
// That authentication integration is achieved using OAuth2, and OpenID Connect (OIDC).
// Where available, Pomerium also supports pulling additional data (like groups) using directory synchronization.
// An additional API token is required for directory sync. https://www.pomerium.com/docs/identity-providers/
// +kubebuilder:validation:XValidation:rule="self.provider != 'hosted' ? has(self.secret) : true",message="secret is required unless provider is 'hosted'",reason="FieldValueRequired",fieldPath=".secret"
type IdentityProvider struct {
	// Provider is the short-hand name of a built-in OpenID Connect (oidc) identity provider to be used for authentication.
	// To use a generic provider, set to <code>oidc</code>.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Enum=apple;auth0;azure;cognito;github;gitlab;google;hosted;oidc;okta;onelogin;ping
	Provider string `json:"provider"`
	// URL is the base path to an identity provider's OpenID connect discovery document.
	// See <a href="https://pomerium.com/docs/identity-providers">Identity Providers</a> guides for details.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:Format=uri
	// +kubebuilder:validation:Pattern=`^https://`
	URL *string `json:"url"`
	// Secret containing IdP provider specific parameters.
	// and must contain at least <code>client_id</code> and <code>client_secret</code> values.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Format="namespace/name"
	Secret string `json:"secret"`
	// ServiceAccountFromSecret is no longer supported,
	// see <a href="https://docs.pomerium.com/docs/overview/upgrading#idp-directory-sync">Upgrade Guide</a>.
	// +optional
	ServiceAccountFromSecret *string `json:"serviceAccountFromSecret,omitempty" deprecated:"idp_directory_sync"`
	// RequestParams to be added as part of a sign-in request using OAuth2 code flow.
	//
	// +kubebuilder:validation:Format="namespace/name"
	// +optional
	RequestParams map[string]string `json:"requestParams,omitempty"`
	// RequestParamsSecret is a reference to a secret for additional parameters you'd prefer not to provide in plaintext.
	// +kubebuilder:validation:Format="namespace/name"
	// +optional
	RequestParamsSecret *string `json:"requestParamsSecret,omitempty"`
	// Scopes Identity provider scopes correspond to access privilege scopes
	// as defined in Section 3.3 of OAuth 2.0 RFC6749.
	// +optional
	Scopes []string `json:"scopes,omitempty"`

	// RefreshDirectory is no longer supported,
	// please see <a href="https://docs.pomerium.com/docs/overview/upgrading#idp-directory-sync">Upgrade Guide</a>.
	//
	// +optional
	RefreshDirectory *RefreshDirectorySettings `json:"refreshDirectory" deprecated:"idp_directory_sync"`
}

// JWTIdentityProvider declares an identity provider whose JWTs are accepted as
// bearer tokens on routes with <code>bearerTokenFormat: jwt</code>. It is meant for
// non-interactive workloads that already hold a JWT - Kubernetes projected
// ServiceAccount tokens, GitHub Actions OIDC tokens, SPIFFE JWT-SVIDs - and does
// not replace the interactive single-sign-on <code>identityProvider</code>.
// Authorization on the verified claims is left to policy (<code>claim/...</code>).
// +kubebuilder:validation:XValidation:rule="self.issuer.startsWith('kubernetes://') ? !has(self.jwksUrl) : true",message="jwksUrl must not be set with a kubernetes:// issuer, as the JWKS URL is then the API server's own endpoint",reason="FieldValueForbidden",fieldPath=".jwksUrl"
type JWTIdentityProvider struct {
	// Issuer is the <code>iss</code> claim tokens must carry, and must be unique across providers.
	// It is also where the signing keys are fetched from, unless <code>jwksUrl</code> is set.
	// <p>
	// The special value <code>kubernetes:///</code> selects the API server of the cluster
	// Pomerium runs in: the actual issuer and JWKS URL are read from Pomerium's own
	// ServiceAccount token at runtime, so tokens projected by this cluster verify
	// without naming the issuer here.
	// </p>
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	Issuer string `json:"issuer"`

	// JWKSURL, when set, skips OpenID Connect discovery and fetches the signing keys
	// from this URL directly. Useful when the issuer URL is not routable from Pomerium.
	// It must not be set together with a <code>kubernetes:///</code> issuer, as the JWKS
	// URL is then the API server's own endpoint.
	// +optional
	// +kubebuilder:validation:Format=uri
	// +kubebuilder:validation:Pattern=`^https://`
	JWKSURL *string `json:"jwksUrl,omitempty"`

	// SupportedAlgs is the allowlist of JWT signing algorithms.
	// Defaults to <code>RS256</code>, <code>ES256</code> and <code>EdDSA</code>.
	// Symmetric (<code>HS*</code>) algorithms and <code>none</code> are not accepted.
	// +optional
	// +kubebuilder:validation:items:Enum=RS256;RS384;RS512;PS256;PS384;PS512;ES256;ES384;ES512;EdDSA
	SupportedAlgs []string `json:"supportedAlgs,omitempty"`

	// Audiences accepted on tokens from this provider. At least one of them must appear
	// in the token's <code>aud</code> claim. Matching is fail-closed: a provider with no
	// audiences would reject every token.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinItems=1
	Audiences []string `json:"audiences"`
}

// RefreshDirectorySettings defines how frequently should directory update.
type RefreshDirectorySettings struct {
	// interval is the time that pomerium will sync your IDP directory.
	// +kubebuilder:validation:Format=duration
	Interval metav1.Duration `json:"interval"`
	// timeout is the maximum time allowed each run.
	// +kubebuilder:validation:Format=duration
	Timeout metav1.Duration `json:"timeout"`
}

// FileStorage defines File storage options.
type FileStorage struct {
	// Path defines the local file system path to store data.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:MinLength=1
	Path string `json:"path"`
}

// PostgresStorage defines Postgres connection parameters.
type PostgresStorage struct {
	// Secret specifies a name of a Secret that must contain
	// <code>connection</code> key. See
	// <a href="https://www.postgresql.org/docs/current/libpq-connect.html#LIBPQ-CONNSTRING">DSN Format and Parameters</a>.
	// Do not set <code>sslrootcert</code>, <code>sslcert</code> and <code>sslkey</code> via connection string,
	// use <code>tlsSecret</code> and <code>caSecret</code> CRD options instead.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Format="namespace/name"
	Secret string `json:"secret"`
	// TLSSecret should refer to a k8s secret of type <code>kubernetes.io/tls</code>
	// and allows to specify an optional client certificate and key,
	// by constructing <code>sslcert</code> and <code>sslkey</code> connection string
	// <a href="https://www.postgresql.org/docs/current/libpq-connect.html#LIBPQ-PARAMKEYWORDS">
	// parameter values</a>.
	//
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Format="namespace/name"
	TLSSecret *string `json:"tlsSecret"`
	// CASecret should refer to a k8s secret with key <code>ca.crt</code> containing CA certificate
	// that, if specified, would be used to populate <code>sslrootcert</code> parameter of the connection string.
	//
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Format="namespace/name"
	CASecret *string `json:"caSecret"`
}

// Storage defines persistent storage option for the databroker
// and is only applied for all-in-one pomerium bootstrap,
// and has no effect for the split-mode deployment.
// If Storage is specified, the `postgres` or `file` parameter should be set.
// Omit setting storage to use the in-memory storage implementation.
type Storage struct {
	// File specifies file storage options.
	// +kubebuilder:validation:Optional
	File *FileStorage `json:"file"`
	// Postgres specifies PostgreSQL database connection parameters
	// +kubebuilder:validation:Optional
	Postgres *PostgresStorage `json:"postgres"`
}

// Authenticate service configuration parameters
type Authenticate struct {
	// AuthenticateURL is a dedicated domain URL
	// the non-authenticated persons would be referred to.
	//
	// <p><ul>
	//  <li>You do not need to create a dedicated <code>Ingress</code> for this
	// 		virtual route, as it is handled by Pomerium internally. </li>
	//	<li>You do need create a secret with corresponding TLS certificate for this route
	//		and reference it via <a href="#prop-certificates"><code>certificates</code></a>.
	//		If you use <code>cert-manager</code> with <code>HTTP01</code> challenge,
	//		you may use <code>pomerium</code> <code>ingressClass</code> to solve it.</li>
	// </ul></p>
	//
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:Format=uri
	// +kubebuilder:validation:Pattern=`^https://`
	URL string `json:"url"`
}

// Cookie customizes HTTP cookie set by Pomerium.
// note that cookie_secret is part of the main configuration secret
type Cookie struct {
	// Name sets the Pomerium session cookie name.
	// Defaults to <code>_pomerium</code>
	// +optional
	Name *string `json:"name,omitempty"`
	// Domain defaults to the same host that set the cookie.
	// If you specify the domain explicitly, then subdomains would also be included.
	// +optional
	Domain *string `json:"domain,omitempty"`
	// HTTPOnly if set to <code>false</code>, the cookie would be accessible from within the JavaScript.
	// Defaults to <code>true</code>.
	// +optional
	HTTPOnly *bool `json:"httpOnly,omitempty"`
	// Expire sets cookie and Pomerium session expiration time.
	// Once session expires, users would have to re-login.
	// If you change this parameter, existing sessions are not affected.
	// <p>See <a href="https://www.pomerium.com/docs/enterprise/about#session-management">Session Management</a>
	// (Enterprise) for a more fine-grained session controls.</p>
	// <p>Defaults to 14 hours.</p>
	// +kubebuilder:validation:Format=duration
	// +optional
	Expire *metav1.Duration `json:"expire,omitempty"`
	// SameSite sets the SameSite option for cookies.
	// Defaults to <code></code>.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:Enum=strict;lax;none
	SameSite *string `json:"sameSite,omitempty"`
}

// MatchSubjectAltNames can be used to add an additional constraint when validating client certificates.
type MatchSubjectAltNames struct {
	DNS               string `json:"dns,omitempty"`
	Email             string `json:"email,omitempty"`
	IPAddress         string `json:"ipAddress,omitempty"`
	URI               string `json:"uri,omitempty"`
	UserPrincipalName string `json:"userPrincipalName,omitempty"`
}

// DownstreamMTLS defines downstream MTLS configuration parameters.
type DownstreamMTLS struct {
	// CA is a bundle of PEM-encoded X.509 certificates that will be treated as trust anchors when verifying client certificates.
	// +optional
	CA []byte `json:"ca,omitempty"`
	// CASecret is a reference to a secret containing the CA. The key should be ca.crt.
	//
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Format="namespace/name"
	CASecret *string `json:"caSecret"`
	// CRL is a bundle of PEM-encoded certificate revocation lists to be consulted during certificate validation.
	// +optional
	CRL []byte `json:"crl,omitempty"`
	// CRLSecret is a reference to a secret containing the CRL. The key should be ca.crl.
	//
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Format="namespace/name"
	CRLSecret *string `json:"crlSecret"`
	// Enforcement controls Pomerium's behavior when a client does not present a trusted client certificate.
	// +optional
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:Enum=policy_with_default_deny;policy;reject_connection
	Enforcement *string `json:"enforcement,omitempty"`
	// Match Subject Alt Names can be used to add an additional constraint when validating client certificates.
	// +optional
	MatchSubjectAltNames *MatchSubjectAltNames `json:"matchSubjectAltNames,omitempty"`
	// MaxVerifyDepth sets a limit on the depth of a certificate chain presented by the client.
	// +optional
	MaxVerifyDepth *uint32 `json:"maxVerifyDepth,omitempty"`
}

// Enterprise defines settings for the embedded enterprise console.
type Enterprise struct {
	// A list of user IDs or email addresses to make administrators.
	// +optional
	Administrators *[]string `json:"administrators,omitzero"`
	// The period for analytics data collection and export to the cloud.
	// +optional
	// +kubebuilder:validation:Format=duration
	AnalyticsCollectInterval *metav1.Duration `json:"analyticsCollectInterval,omitzero"`
	// The analytics URL.
	// +optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:Format=uri
	AnalyticsURL *string `json:"analyticsUrl,omitzero"`
	// A list of audiences for verifying the signing key.
	// +optional
	Audiences *[]string `json:"audiences,omitzero"`
	// The URL for the authenticate service.
	// +optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:Format=uri
	AuthenticateServiceURL *string `json:"authenticateServiceUrl,omitzero"`
	// When true, create the bootstrap service account in the database.
	// +optional
	BootstrapServiceAccount *bool `json:"bootstrapServiceAccount,omitzero"`
	// The directory to store cache data.
	// +optional
	CacheDirectory *string `json:"cacheDirectory,omitzero"`
	// How many approvals are required to deploy a changeset.
	// +optional
	ChangesetRequiredApprovalCount *uint32 `json:"changesetRequiredApprovalCount,omitzero"`
	// The customer ID.
	// +optional
	CustomerID *string `json:"customerId,omitzero"`
	// Disables all namespace checks.
	// +optional
	DangerouslyDisableAllNamespaceChecks *bool `json:"dangerouslyDisableAllNamespaceChecks,omitzero"`
	// A file containing the base64-encoded database encryption key.
	// +optional
	DatabaseEncryptionKeyFile *string `json:"databaseEncryptionKeyFile,omitzero"`
	// A file containing the raw database encryption key.
	// +optional
	DatabaseEncryptionKeyRawFile *string `json:"databaseEncryptionKeyRawFile,omitzero"`
	// The databroker service URLs.
	// +optional
	DatabrokerServiceURLs *[]string `json:"databrokerServiceUrls,omitzero"`
	// The address to expose pprof debug endpoints.
	// +optional
	DebugAddress *string `json:"debugAddress,omitzero"`
	// Dumps the databroker configuration. This is a debug option to be used
	// only when specified by Pomerium Support.
	// +optional
	DebugConfigDump *bool `json:"debugConfigDump,omitzero"`
	// The directory provider for directory sync.
	// +optional
	DirectoryProvider *string `json:"directoryProvider,omitzero"`
	// The directory provider refresh interval.
	// +optional
	// +kubebuilder:validation:Format=duration
	DirectoryProviderRefreshInterval *metav1.Duration `json:"directoryProviderRefreshInterval,omitzero"`
	// The directory provider refresh timeout.
	// +optional
	// +kubebuilder:validation:Format=duration
	DirectoryProviderRefreshTimeout *metav1.Duration `json:"directoryProviderRefreshTimeout,omitzero"`
	// Disables the feedback widget.
	// +optional
	DisableFeedbackWidget *bool `json:"disableFeedbackWidget,omitzero"`
	// Disables remote diagnostics.
	// +optional
	DisableRemoteDiagnostics *bool `json:"disableRemoteDiagnostics,omitzero"`
	// Indexes remote session recording metadata locally for more efficient
	// querying.
	// +optional
	EnableSessionRecordingQuerierCache *bool `json:"enableSessionRecordingQuerierCache,omitzero"`
	// Validates the license key offline, without contacting the license server.
	// +optional
	LicenseKeyValidateOffline *bool `json:"licenseKeyValidateOffline,omitzero"`
	// The enterprise console log level. Defaults to info.
	// +optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:Enum=trace;debug;info;warn;error;fatal
	LogLevel *string `json:"logLevel,omitzero"`
	// The address to expose console metrics in Prometheus format.
	// +optional
	MetricsAddress *string `json:"metricsAddress,omitzero"`
	// Overrides the certificate name used for the databroker connection.
	// +optional
	OverrideCertificateName *string `json:"overrideCertificateName,omitzero"`
	// The path to Prometheus data.
	// +optional
	PrometheusDataDirectory *string `json:"prometheusDataDirectory,omitzero"`
	// The address the embedded Prometheus listens on, as host:port.
	// +optional
	PrometheusListenAddress *string `json:"prometheusListenAddress,omitzero"`
	// The Prometheus scrape frequency.
	// +optional
	// +kubebuilder:validation:Format=duration
	PrometheusScrapeInterval *metav1.Duration `json:"prometheusScrapeInterval,omitzero"`
	// Secret containing enterprise specific parameters. Supported keys:
	//   - database_encryption_key
	//   - database_url
	//   - directory_provider_options
	//   - license_key
	//   - prometheus_url
	//   - session_recording_options
	// +optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Format="namespace/name"
	Secret *string `json:"secret,omitzero"`
	// A file containing the base64-encoded shared secret.
	// +optional
	SharedSecretFile *string `json:"sharedSecretFile,omitzero"`
	// A file containing the raw shared secret.
	// +optional
	SharedSecretRawFile *string `json:"sharedSecretRawFile,omitzero"`
	// A file containing the base64-encoded signing key.
	// +optional
	SigningKeyFile *string `json:"signingKeyFile,omitzero"`
	// A file containing the raw signing key.
	// +optional
	SigningKeyRawFile *string `json:"signingKeyRawFile,omitzero"`
	// Secret containing the enterprise TLS certificate authority.
	// +optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Format="namespace/name"
	TLSCertificateAuthoritySecret *string `json:"tlsCertificateAuthoritySecret,omitzero"`
	// Derives the TLS certificate for this domain name from the shared secret.
	// +optional
	TLSDerive *string `json:"tlsDerive,omitzero"`
	// Disables remote hosts' TLS certificate chain and hostname checks.
	// +optional
	TLSInsecureSkipVerify *bool `json:"tlsInsecureSkipVerify,omitzero"`
	// Secret containing the enterprise TLS certificate.
	// +optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Format="namespace/name"
	TLSSecret *string `json:"tlsSecret,omitzero"`
	// The URL to host the enterprise console at. The enterprise console is
	// only enabled when this is set.
	// +optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:Format=uri
	URL *string `json:"url,omitzero"`
	// When false, forwards static requests to localhost:3000. Defaults to true.
	// +optional
	UseStaticAssets *bool `json:"useStaticAssets,omitzero"`
	// How much validation to perform. Defaults to static.
	// +optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:Enum=disabled;static;full
	ValidationMode *string `json:"validationMode,omitzero"`
}

// PomeriumSpec defines Pomerium-specific configuration parameters.
// +kubebuilder:validation:XValidation:rule="!has(self.identityProvider) || has(self.authenticate)",message="authenticate is required if identityProvider is set",reason="FieldValueRequired",fieldPath=".authenticate"
// +kubebuilder:validation:XValidation:rule="!has(self.authenticate) || has(self.identityProvider)",message="identityProvider is required if authenticate is set",reason="FieldValueRequired",fieldPath=".identityProvider"
type PomeriumSpec struct {
	// AccessLogFields sets the <a href="https://www.pomerium.com/docs/reference/access-log-fields">access fields</a> to log.
	AccessLogFields *[]string `json:"accessLogFields,omitempty"`

	// Authenticate sets authenticate service parameters.
	// If not specified, a Pomerium-hosted authenticate service would be used.
	// +kubebuilder:validation:Optional
	Authenticate *Authenticate `json:"authenticate"`

	// AuthorizeLogFields sets the <a href="https://www.pomerium.com/docs/reference/authorize-log-fields">authorize fields</a> to log.
	AuthorizeLogFields *[]string `json:"authorizeLogFields,omitempty"`

	// Certificates is a list of secrets of type TLS to use
	// +kubebuilder:validation:Format="namespace/name"
	// +optional
	Certificates []string `json:"certificates"`

	// CASecret should refer to k8s secrets with key <code>ca.crt</code> containing a CA certificate.
	// +optional
	CASecrets []string `json:"caSecrets"`

	// Cookie defines Pomerium session cookie options.
	// +optional
	Cookie *Cookie `json:"cookie,omitempty"`

	// IdentityProvider configure single-sign-on authentication and user identity details
	// by integrating with your <a href="https://www.pomerium.com/docs/identity-providers/">Identity Provider</a>
	//
	// +kubebuilder:validation:Optional
	IdentityProvider *IdentityProvider `json:"identityProvider"`

	// JWTClaimHeaders convert claims from the assertion token
	// into HTTP headers and adds them into JWT assertion header.
	// Please make sure to read
	// <a href="https://www.pomerium.com/docs/capabilities/getting-users-identity">
	// Getting User Identity</a> guide.
	//
	// +optional
	JWTClaimHeaders map[string]string `json:"jwtClaimHeaders,omitempty"`

	// MCPAllowedClientIDDomains specifies the allowed domains for MCP client ID metadata URLs.
	// This is required when MCP is enabled.
	// See <a href="https://www.pomerium.com/docs/reference/mcp">MCP Settings</a>.
	// +optional
	MCPAllowedClientIDDomains []string `json:"mcpAllowedClientIdDomains,omitempty"`

	// MCPAllowedASMetadataDomains specifies the allowed domains for upstream AS/PRM metadata URLs.
	// Supports wildcard patterns like "*.example.com".
	// This restricts which domains Pomerium will contact during upstream OAuth discovery
	// (resource_metadata from WWW-Authenticate, authorization_servers from PRM).
	// See <a href="https://www.pomerium.com/docs/reference/mcp">MCP Settings</a>.
	// +optional
	MCPAllowedASMetadataDomains []string `json:"mcpAllowedAsMetadataDomains,omitempty"`

	// PassIdentityHeaders sets the <a href="https://www.pomerium.com/docs/reference/pass-identity-headers">pass identity headers</a> option.
	PassIdentityHeaders *bool `json:"passIdentityHeaders,omitempty"`

	// ProgrammaticRedirectDomains specifies a list of domains that can be used for
	// <a href="https://www.pomerium.com/docs/capabilities/programmatic-access">programmatic redirects</a>.
	ProgrammaticRedirectDomains []string `json:"programmaticRedirectDomains,omitempty"`

	// RuntimeFlags sets the <a href="https://www.pomerium.com/docs/reference/runtime-flags">runtime flags</a> to enable/disable certain features.
	RuntimeFlags map[string]bool `json:"runtimeFlags,omitempty"`

	// Secrets references a Secret with Pomerium bootstrap parameters.
	//
	// <p>
	// <ul>
	// 	<li><a href="https://pomerium.com/docs/reference/shared-secret"><code>shared_secret</code></a>
	//		- secures inter-Pomerium service communications.
	//	</li>
	// 	<li><a href="https://pomerium.com/docs/reference/cookie-secret"><code>cookie_secret</code></a>
	//		- encrypts Pomerium session browser cookie.
	//		See also other <a href="#cookie">Cookie</a> parameters.
	//	</li>
	// 	<li><a href="https://pomerium.com/docs/reference/signing-key"><code>signing_key</code></a>
	//		signs Pomerium JWT assertion header. See
	//		<a href="https://www.pomerium.com/docs/capabilities/getting-users-identity">Getting the user's identity</a>
	//		guide.
	//	</li>
	// </ul>
	// </p>
	// <p>
	// In a default Pomerium installation manifest, they would be generated via a
	// <a href="https://github.com/pomerium/ingress-controller/blob/main/config/gen_secrets/job.yaml">one-time job</a>
	// and stored in a <code>pomerium/bootstrap</code> Secret.
	// You may re-run the job to rotate the secrets, or update the Secret values manually.
	// </p>
	// <p>
	// When defining the Secret in a manifest, put raw values in <code>stringData</code> so
	// Kubernetes base64-encodes them. Use <code>data</code> only when values are already
	// base64-encoded.
	// </p>
	// <p>
	// Example: <code>stringData.shared_secret</code> and <code>stringData.cookie_secret</code> are
	// raw strings, while <code>data.signing_key</code> is base64-encoded.
	// </p>
	//
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Format="namespace/name"
	Secrets string `json:"secrets"`

	// SetResponseHeaders specifies a mapping of HTTP Header to be added globally to all managed routes and pomerium's authenticate service.
	// +optional
	// See <a href="https://www.pomerium.com/docs/reference/set-response-headers">Set Response Headers</a>
	SetResponseHeaders map[string]string `json:"setResponseHeaders,omitempty"`

	// Storage defines persistent storage for sessions and other data.
	// See <a href="https://www.pomerium.com/docs/internals/data-storage">Storage</a> for details.
	// If no storage is specified, Pomerium would use a transient in-memory storage (not recommended for production).
	//
	// +kubebuilder:validation:Optional
	Storage *Storage `json:"storage,omitempty"`

	// Timeout specifies the <a href="https://www.pomerium.com/docs/reference/global-timeouts">global timeouts</a> for all routes.
	Timeouts *Timeouts `json:"timeouts,omitempty"`

	// UseProxyProtocol enables <a href="https://www.pomerium.com/docs/reference/use-proxy-protocol">PROXY protocol</a> support.
	UseProxyProtocol *bool `json:"useProxyProtocol,omitempty"`

	// CodecType sets the <a href="https://www.pomerium.com/docs/reference/codec-type">Codec Type</a>.
	//
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Enum=auto;http1;http2;http3
	CodecType *string `json:"codecType,omitempty"`

	// BearerTokenFormat sets the <a href="https://www.pomerium.com/docs/reference/bearer-token-format">Bearer Token Format</a>.
	//
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Enum=default;idp_access_token;idp_identity_token;jwt
	BearerTokenFormat *string `json:"bearerTokenFormat,omitempty"`

	// IdentityProviders declares the identity providers whose JWTs are accepted as bearer
	// tokens on routes with <code>bearerTokenFormat: jwt</code>. The map key is the provider
	// name, referenced from the <code>identity_providers</code> Ingress annotation to narrow
	// a route to a subset of the providers; a route that names none accepts all of them.
	// +optional
	// +kubebuilder:validation:XValidation:rule="self.all(k, k != '' && k == k.lowerAscii() && !k.contains('/'))",message="identity provider names must be non-empty, lowercase and must not contain '/'"
	IdentityProviders map[string]JWTIdentityProvider `json:"identityProviders,omitempty"`

	// IDPAccessTokenAllowedAudiences specifies the
	// <a href="https://www.pomerium.com/docs/reference/idp-access-token-allowed-audiences">idp access token allowed audiences</a>
	// list.
	IDPAccessTokenAllowedAudiences *[]string `json:"idpAccessTokenAllowedAudiences,omitempty"`

	// OTEL sets the <a href="https://www.pomerium.com/docs/reference/tracing">OpenTelemetry Tracing</a>.
	OTEL *OTEL `json:"otel,omitempty"`

	// DownstreamMTLS sets the <a href="https://www.pomerium.com/docs/reference/downstream-mtls-settings">Downstream MTLS Settings</a>.
	DownstreamMTLS *DownstreamMTLS `json:"downstreamMtls,omitempty"`

	// CircuitBreakerThresholds sets the circuit breaker thresholds settings.
	CircuitBreakerThresholds *CircuitBreakerThresholds `json:"circuitBreakerThresholds,omitempty"`

	// DataBroker sets the databroker settings.
	DataBroker *DataBroker `json:"dataBroker,omitempty"`

	// DNS sets the dns settings.
	DNS *DNS `json:"dns,omitempty"`

	// SSH sets the ssh settings.
	SSH *SSH `json:"ssh,omitempty"`

	// AllowUpgrades sets the allowed upgrade types.
	AllowUpgrades *[]string `json:"allowUpgrades,omitempty"`

	// CertificateAutoProvision sets the certificate auto provision settings.
	// This is a fallback for routes that are not defined via Ingress or
	// Gateway resources. When configured, cert-manager certificate resources
	// will be created for any routes which have no matching TLS certificate.
	//
	// +kubebuilder:validation:Optional
	CertificateAutoProvision *CertificateAutoProvision `json:"certificateAutoProvision,omitzero"`

	// EnvoyDynamicExtensions file paths to the extensions to be loaded by Envoy at runtime.
	EnvoyDynamicExtensions *[]string `json:"envoyDynamicExtensions,omitempty"`

	// NormalizePath controls whether request URI paths will be normalized
	// according to RFC 3986. Defaults to true.
	//
	// +kubebuilder:validation:Optional
	NormalizePath *bool `json:"normalizePath,omitempty"`

	// MergeSlashes controls whether adjacent slashes in the request URI path
	// will be merged into one. Defaults to true.
	//
	// +kubebuilder:validation:Optional
	MergeSlashes *bool `json:"mergeSlashes,omitempty"`

	// RejectPathSemicolons controls whether requests with a semicolon in the URI
	// path, either literal or percent-encoded (%3B), will be rejected with a 400
	// response. Semicolons in the query string are always allowed. Defaults to
	// true.
	//
	// +kubebuilder:validation:Optional
	RejectPathSemicolons *bool `json:"rejectPathSemicolons,omitempty"`

	// PathWithEscapedSlashesAction controls the behavior for a request with an
	// escaped slash or backslash character in the URI path. This operation will
	// occur before path normalization and the merge slashes operation. The
	// default behavior is reject_request.
	//
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Enum=keep_unchanged;reject_request;unescape_and_redirect;unescape_and_forward
	PathWithEscapedSlashesAction *string `json:"pathWithEscapedSlashesAction,omitempty"`

	// HeadersWithUnderscoresAction controls the behavior for a request with a
	// header name containing an underscore character. The default behavior is
	// reject_request.
	//
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Enum=allow;reject_request;drop_header
	HeadersWithUnderscoresAction *string `json:"headersWithUnderscoresAction,omitempty"`

	// Enterprise options for the embedded enterprise console.
	//
	// +optional
	Enterprise *Enterprise `json:"enterprise,omitzero"`

	// OIDCBridge configures the default OIDC bridge settings for all routes.
	// A route may override these settings entirely with the oidc_bridge,
	// oidc_bridge_redirect_uris and oidc_bridge_secret Ingress annotations.
	//
	// +kubebuilder:validation:Optional
	OIDCBridge *OIDCBridge `json:"oidcBridge,omitempty"`
}

// OIDCBridge configures the OIDC bridge, which lets upstream applications
// authenticate users via OpenID Connect with Pomerium acting as the provider.
type OIDCBridge struct {
	// Enabled controls whether the OIDC bridge feature is enabled for all routes.
	//
	// +kubebuilder:validation:Optional
	Enabled *bool `json:"enabled,omitempty"`

	// SecretRef references a `namespace/name` secret with the "client_secret" key, which
	// is the client secret to use for upstream applications that do not support
	// public clients / PKCE.
	//
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Format="namespace/name"
	SecretRef *string `json:"secretRef,omitempty"`

	// List of allowed redirect_uris. By default allows any subpath of the configured
	// route's `to` address.
	//
	// +kubebuilder:validation:Optional
	RedirectURIs []string `json:"redirectUris,omitempty"`
}

// OTEL configures OpenTelemetry.
type OTEL struct {
	// An OTLP/gRPC or OTLP/HTTP base endpoint URL with optional port.<br/>Example: `http://localhost:4318`
	//
	// +kubebuilder:validation:Required
	Endpoint string `json:"endpoint"`

	// Valid values are `"grpc"` or `"http/protobuf"`.
	//
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Enum=grpc;http/protobuf
	Protocol string `json:"protocol"`

	// Extra headers
	Headers map[string]string `json:"headers,omitempty"`

	// Export request timeout duration
	//
	// +kubebuilder:validation:Format=duration
	// +kubebuilder:validation:Optional
	Timeout *metav1.Duration `json:"timeout,omitempty"`

	// Sampling sets sampling probability between [0, 1].
	//
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Format=number
	Sampling *string `json:"sampling,omitempty"`

	// ResourceAttributes sets the additional attributes to be added to the trace.
	//
	// +kubebuilder:validation:Optional
	ResourceAttributes map[string]string `json:"resourceAttributes,omitempty"`

	// BSPScheduleDelay sets interval between two consecutive exports
	//
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Format=duration
	BSPScheduleDelay *metav1.Duration `json:"bspScheduleDelay,omitempty"`

	// BSPMaxExportBatchSize sets the maximum number of spans to export in a single batch
	//
	// +kubebuilder:validation:Optional
	BSPMaxExportBatchSize *int32 `json:"bspMaxExportBatchSize,omitempty"`

	// LogLevel sets the log level for the OpenTelemetry SDK.
	//
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Enum=trace;debug;info;warn;error
	LogLevel *string `json:"logLevel,omitempty"`
}

// Timeouts allows to configure global timeouts for all routes.
type Timeouts struct {
	// Read specifies the amount of time for the entire request stream to be received from the client.
	// +kubebuilder:validation:Format=duration
	// +optional
	Read *metav1.Duration `json:"read,omitempty"`

	// Write specifies max stream duration is the maximum time that a stream’s lifetime will span.
	// An HTTP request/response exchange fully consumes a single stream.
	// Therefore, this value must be greater than read_timeout as it covers both request and response time.
	// +kubebuilder:validation:Format=duration
	// +optional
	Write *metav1.Duration `json:"write,omitempty"`

	// Idle specifies the time at which a downstream or upstream connection will be terminated if there are no active streams.
	// +kubebuilder:validation:Format=duration
	// +optional
	Idle *metav1.Duration `json:"idle,omitempty"`
}

// CircuitBreakerThresholds are the circuit breaker thresholds.
type CircuitBreakerThresholds struct {
	// MaxConnections sets the maximum number of connections that Envoy will
	// make to the upstream cluster. If not specified, the default is 1024.
	//
	// +kubebuilder:validation:Optional
	MaxConnections *uint32 `json:"maxConnections,omitempty"`
	// MaxPendingRequests sets the maximum number of pending requests that
	// Envoy will allow to the upstream cluster. If not specified, the
	// default is 1024. This limit is applied as a connection limit for
	// non-HTTP traffic.
	//
	// +kubebuilder:validation:Optional
	MaxPendingRequests *uint32 `json:"maxPendingRequests,omitempty"`
	// MaxRequests sets the maximum number of parallel requests that Envoy
	// will make to the upstream cluster. If not specified, the default is
	// 1024. This limit does not apply to non-HTTP traffic.
	//
	// +kubebuilder:validation:Optional
	MaxRequests *uint32 `json:"maxRequests,omitempty"`
	// MaxRetries sets the maximum number of parallel retries that Envoy
	// will allow to the upstream cluster. If not specified, the default is 3.
	//
	// +kubebuilder:validation:Optional
	MaxRetries *uint32 `json:"maxRetries,omitempty"`
	// MaxConnectionPools sets the maximum number of connection pools per
	// cluster that Envoy will concurrently support at once. If not specified,
	// the default is unlimited. Set this for clusters which create a large
	// number of connection pools.
	//
	// +kubebuilder:validation:Optional
	MaxConnectionPools *uint32 `json:"maxConnectionPools"`
}

// DataBroker are the databroker settings.
type DataBroker struct {
	// ClusterLeaderID defines the cluster leader in a clustered databroker.
	// +kubebuilder:validation:Optional
	ClusterLeaderID *string `json:"clusterLeaderId,omitempty"`
}

// DNS are the dns settings.
type DNS struct {
	// LookupFamily is the DNS IP address resolution policy.
	//
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Enum=auto;v4_only;v6_only;v4_preferred;all
	LookupFamily *string `json:"lookupFamily,omitempty"`
	// FailureRefreshRate is the rate at which DNS lookups are refreshed when requests are failing.
	//
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Format=duration
	FailureRefreshRate *metav1.Duration `json:"failureRefreshRate,omitempty"`
	// QueryTimeout is the amount of time each name server is given to respond to a query on the first try of any given server.
	//
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Format=duration
	QueryTimeout *metav1.Duration `json:"queryTimeout,omitempty"`
	// QueryTries is the maximum number of query attempts the resolver will make before giving up. Each attempt may use a different name server.
	//
	// +kubebuilder:validation:Optional
	QueryTries *uint32 `json:"queryTries,omitempty"`
	// RefreshRate is the rate at which DNS lookups are refreshed.
	//
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Format=duration
	RefreshRate *metav1.Duration `json:"refreshRate,omitempty"`
	// UDPMaxQueries caps the number of UDP based DNS queries on a single port.
	//
	// +kubebuilder:validation:Optional
	UDPMaxQueries *uint32 `json:"udpMaxQueries,omitempty"`
	// UseTCP uses TCP for all DNS queries instead of the default protocol UDP.
	//
	// +kubebuilder:validation:Optional
	UseTCP *bool `json:"useTcp,omitempty"`
}

// SSH are the ssh settings.
type SSH struct {
	// +kubebuilder:validation:Optional
	HostKeySecrets *[]string `json:"hostKeySecrets"`
	// +kubebuilder:validation:Optional
	UserCAKeySecret *string `json:"userCaKeySecret"`
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Format=duration
	TwoPersonApprovalRequestTimeout *metav1.Duration `json:"twoPersonApprovalRequestTimeout,omitempty"`
}

// CertificateAutoProvision are the settings for automatically provisioning certificates.
type CertificateAutoProvision struct {
	// The cert-manager ClusterIssuer that will be used for new certificates.
	// Certificates will be created in the same namespace as the controller
	// pod.
	//
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:MinLength=1
	ClusterIssuer *string `json:"clusterIssuer"`
	// The cert-manager Issuer that will be used for new certificates.
	// Certificates will be created in the same namespace as the Issuer.
	//
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Format="namespace/name"
	Issuer *string `json:"issuer"`
}

// ResourceStatus represents the outcome of the latest attempt to reconcile
// relevant Kubernetes resource with Pomerium.
type ResourceStatus struct {
	// ObservedGeneration represents the <code>.metadata.generation</code> that was last presented to Pomerium.
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// ObservedAt is when last reconciliation attempt was made.
	ObservedAt metav1.Time `json:"observedAt,omitempty"`
	// Reconciled is whether this object generation was successfully synced with pomerium.
	Reconciled bool `json:"reconciled"`
	// Error that prevented latest observedGeneration to be synchronized with Pomerium.
	// +optional
	Error *string `json:"error"`
	// Warnings while parsing the resource.
	// +optional
	Warnings []string `json:"warnings"`
}

// CertificateAutoProvisionStatus tracks the status of the certificate auto-provision
// controller.
type CertificateAutoProvisionStatus struct {
	// +optional
	DataBrokerLastUpdated metav1.Time `json:"dataBrokerLastUpdated,omitzero"`
}

// PomeriumStatus represents configuration and Ingress status.
type PomeriumStatus struct {
	// Status of certificate auto provisioning.
	// +optional
	CertificateAutoProvisionStatus *CertificateAutoProvisionStatus `json:"certificateAutoProvisionStatus,omitzero"`
	// Routes provide per-Ingress status.
	Routes map[string]ResourceStatus `json:"ingress,omitempty"`
	// SettingsStatus represent most recent main configuration reconciliation status.
	SettingsStatus *ResourceStatus `json:"settingsStatus,omitempty"`
}

//+kubebuilder:object:root=true
//+kubebuilder:subresource:status
//+kubebuilder:resource:path=pomerium
//+kubebuilder:resource:scope=Cluster

// Pomerium define runtime-configurable Pomerium settings
// that do not fall into the category of deployment parameters
type Pomerium struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   PomeriumSpec   `json:"spec,omitempty"`
	Status PomeriumStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// PomeriumList contains a list of Settings
type PomeriumList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Pomerium `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Pomerium{}, &PomeriumList{})
}
