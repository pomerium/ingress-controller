---
title: Kubernetes Deployment Reference
sidebar_label: Reference
description: Reference for Pomerium settings in Kubernetes deployments.
---

Pomerium-specific parameters should be configured via the `ingress.pomerium.io/Pomerium` CRD.
The default Pomerium deployment is listening to the CRD `global`, that may be customized via command line parameters.

Pomerium posts updates to the CRD <a href="#status">`/status`</a>:
```shell
kubectl describe pomerium
```

Kubernetes-specific deployment parameters should be added via `kustomize` to the manifests.

## Spec

PomeriumSpec defines Pomerium-specific configuration parameters.

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>accessLogFields</code>&#160;&#160;
                    <strong>[]string</strong>&#160;
                </p>
                <p>
                    AccessLogFields sets the <a href="https://www.pomerium.com/docs/reference/access-log-fields">access fields</a> to log.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>allowUpgrades</code>&#160;&#160;
                    <strong>[]string</strong>&#160;
                </p>
                <p>
                    AllowUpgrades sets the allowed upgrade types.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>authenticate</code>&#160;&#160;
                    <strong>object</strong>&#160;
                    (<a href="#authenticate">authenticate</a>)
                </p>
                <p>
                    Authenticate sets authenticate service parameters. If not specified, a Pomerium-hosted authenticate service would be used.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>authorizeLogFields</code>&#160;&#160;
                    <strong>[]string</strong>&#160;
                </p>
                <p>
                    AuthorizeLogFields sets the <a href="https://www.pomerium.com/docs/reference/authorize-log-fields">authorize fields</a> to log.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>bearerTokenFormat</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    BearerTokenFormat sets the <a href="https://www.pomerium.com/docs/reference/bearer-token-format">Bearer Token Format</a>.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>caSecrets</code>&#160;&#160;
                    <strong>[]string</strong>&#160;
                </p>
                <p>
                    CASecret should refer to k8s secrets with key <code>ca.crt</code> containing a CA certificate.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>certificateAutoProvision</code>&#160;&#160;
                    <strong>object</strong>&#160;
                    (<a href="#certificateautoprovision">certificateAutoProvision</a>)
                </p>
                <p>
                    CertificateAutoProvision sets the certificate auto provision settings. This is a fallback for routes that are not defined via Ingress or Gateway resources. When configured, cert-manager certificate resources will be created for any routes which have no matching TLS certificate.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>certificates</code>&#160;&#160;
                    <strong>[]string</strong>&#160;
                    (namespace/name)
                </p>
                <p>
                    Certificates is a list of secrets of type TLS to use
                </p>
                Format: reference to Kubernetes resource with namespace prefix: <code>namespace/name</code> format.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>circuitBreakerThresholds</code>&#160;&#160;
                    <strong>object</strong>&#160;
                    (<a href="#circuitbreakerthresholds">circuitBreakerThresholds</a>)
                </p>
                <p>
                    CircuitBreakerThresholds sets the circuit breaker thresholds settings.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>codecType</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    CodecType sets the <a href="https://www.pomerium.com/docs/reference/codec-type">Codec Type</a>.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>cookie</code>&#160;&#160;
                    <strong>object</strong>&#160;
                    (<a href="#cookie">cookie</a>)
                </p>
                <p>
                    Cookie defines Pomerium session cookie options.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>dataBroker</code>&#160;&#160;
                    <strong>object</strong>&#160;
                    (<a href="#databroker">dataBroker</a>)
                </p>
                <p>
                    DataBroker sets the databroker settings.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>dns</code>&#160;&#160;
                    <strong>object</strong>&#160;
                    (<a href="#dns">dns</a>)
                </p>
                <p>
                    DNS sets the dns settings.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>downstreamMtls</code>&#160;&#160;
                    <strong>object</strong>&#160;
                    (<a href="#downstreammtls">downstreamMtls</a>)
                </p>
                <p>
                    DownstreamMTLS sets the <a href="https://www.pomerium.com/docs/reference/downstream-mtls-settings">Downstream MTLS Settings</a>.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>enterprise</code>&#160;&#160;
                    <strong>object</strong>&#160;
                    (<a href="#enterprise">enterprise</a>)
                </p>
                <p>
                    Enterprise options for the embedded enterprise console.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>envoyDynamicExtensions</code>&#160;&#160;
                    <strong>[]string</strong>&#160;
                </p>
                <p>
                    EnvoyDynamicExtensions file paths to the extensions to be loaded by Envoy at runtime.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>headersWithUnderscoresAction</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    HeadersWithUnderscoresAction controls the behavior for a request with a header name containing an underscore character. The default behavior is reject_request.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>identityProvider</code>&#160;&#160;
                    <strong>object</strong>&#160;
                    (<a href="#identityprovider">identityProvider</a>)
                </p>
                <p>
                    IdentityProvider configure single-sign-on authentication and user identity details by integrating with your <a href="https://www.pomerium.com/docs/identity-providers/">Identity Provider</a>
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>identityProviders</code>&#160;&#160;
                    <strong>map[string]</strong>
                    <a href="#identityproviders">identityProviders</a>
                </p>
                <p>
                    IdentityProviders declares the identity providers whose JWTs are accepted as bearer tokens on routes with <code>bearerTokenFormat: jwt</code>. The map key is the provider name, referenced from the <code>identity_providers</code> Ingress annotation to narrow a route to a subset of the providers; a route that names none accepts all of them.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>idpAccessTokenAllowedAudiences</code>&#160;&#160;
                    <strong>[]string</strong>&#160;
                </p>
                <p>
                    IDPAccessTokenAllowedAudiences specifies the <a href="https://www.pomerium.com/docs/reference/idp-access-token-allowed-audiences">idp access token allowed audiences</a> list.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>jwtClaimHeaders</code>&#160;&#160;
                    <strong>map[string]string</strong>
                </p>
                <p>
                    JWTClaimHeaders convert claims from the assertion token into HTTP headers and adds them into JWT assertion header. Please make sure to read <a href="https://www.pomerium.com/docs/capabilities/getting-users-identity"> Getting User Identity</a> guide.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>mcpAllowedAsMetadataDomains</code>&#160;&#160;
                    <strong>[]string</strong>&#160;
                </p>
                <p>
                    MCPAllowedASMetadataDomains specifies the allowed domains for upstream AS/PRM metadata URLs. Supports wildcard patterns like "*.example.com". This restricts which domains Pomerium will contact during upstream OAuth discovery (resource_metadata from WWW-Authenticate, authorization_servers from PRM). See <a href="https://www.pomerium.com/docs/reference/mcp">MCP Settings</a>.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>mcpAllowedClientIdDomains</code>&#160;&#160;
                    <strong>[]string</strong>&#160;
                </p>
                <p>
                    MCPAllowedClientIDDomains specifies the allowed domains for MCP client ID metadata URLs. This is required when MCP is enabled. See <a href="https://www.pomerium.com/docs/reference/mcp">MCP Settings</a>.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>mergeSlashes</code>&#160;&#160;
                    <strong>boolean</strong>&#160;
                </p>
                <p>
                    MergeSlashes controls whether adjacent slashes in the request URI path will be merged into one. Defaults to true.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>normalizePath</code>&#160;&#160;
                    <strong>boolean</strong>&#160;
                </p>
                <p>
                    NormalizePath controls whether request URI paths will be normalized according to RFC 3986. Defaults to true.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>oidcBridge</code>&#160;&#160;
                    <strong>object</strong>&#160;
                    (<a href="#oidcbridge">oidcBridge</a>)
                </p>
                <p>
                    OIDCBridge configures the default OIDC bridge settings for all routes. A route may override these settings entirely with the oidc_bridge, oidc_bridge_redirect_uris and oidc_bridge_secret Ingress annotations.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>otel</code>&#160;&#160;
                    <strong>object</strong>&#160;
                    (<a href="#otel">otel</a>)
                </p>
                <p>
                    OTEL sets the <a href="https://www.pomerium.com/docs/reference/tracing">OpenTelemetry Tracing</a>.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>passIdentityHeaders</code>&#160;&#160;
                    <strong>boolean</strong>&#160;
                </p>
                <p>
                    PassIdentityHeaders sets the <a href="https://www.pomerium.com/docs/reference/pass-identity-headers">pass identity headers</a> option.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>pathWithEscapedSlashesAction</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    PathWithEscapedSlashesAction controls the behavior for a request with an escaped slash or backslash character in the URI path. This operation will occur before path normalization and the merge slashes operation. The default behavior is reject_request.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>programmaticRedirectDomains</code>&#160;&#160;
                    <strong>[]string</strong>&#160;
                </p>
                <p>
                    ProgrammaticRedirectDomains specifies a list of domains that can be used for <a href="https://www.pomerium.com/docs/capabilities/programmatic-access">programmatic redirects</a>.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>rejectPathSemicolons</code>&#160;&#160;
                    <strong>boolean</strong>&#160;
                </p>
                <p>
                    RejectPathSemicolons controls whether requests with a semicolon in the URI path, either literal or percent-encoded (%3B), will be rejected with a 400 response. Semicolons in the query string are always allowed. Defaults to true.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>runtimeFlags</code>&#160;&#160;
                    <strong>map[string]boolean</strong>
                </p>
                <p>
                    RuntimeFlags sets the <a href="https://www.pomerium.com/docs/reference/runtime-flags">runtime flags</a> to enable/disable certain features.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>secrets</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (namespace/name)
                </p>
                <p>
                    <strong>Required.</strong>&#160;
                    Secrets references a Secret with Pomerium bootstrap parameters. <p> <ul> <li><a href="https://pomerium.com/docs/reference/shared-secret"><code>shared_secret</code></a> - secures inter-Pomerium service communications. </li> <li><a href="https://pomerium.com/docs/reference/cookie-secret"><code>cookie_secret</code></a> - encrypts Pomerium session browser cookie. See also other <a href="#cookie">Cookie</a> parameters. </li> <li><a href="https://pomerium.com/docs/reference/signing-key"><code>signing_key</code></a> signs Pomerium JWT assertion header. See <a href="https://www.pomerium.com/docs/capabilities/getting-users-identity">Getting the user's identity</a> guide. </li> </ul> </p> <p> In a default Pomerium installation manifest, they would be generated via a <a href="https://github.com/pomerium/ingress-controller/blob/main/config/gen_secrets/job.yaml">one-time job</a> and stored in a <code>pomerium/bootstrap</code> Secret. You may re-run the job to rotate the secrets, or update the Secret values manually. </p> <p> When defining the Secret in a manifest, put raw values in <code>stringData</code> so Kubernetes base64-encodes them. Use <code>data</code> only when values are already base64-encoded. </p> <p> Example: <code>stringData.shared_secret</code> and <code>stringData.cookie_secret</code> are raw strings, while <code>data.signing_key</code> is base64-encoded. </p>
                </p>
                Format: reference to Kubernetes resource with namespace prefix: <code>namespace/name</code> format.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>setResponseHeaders</code>&#160;&#160;
                    <strong>map[string]string</strong>
                </p>
                <p>
                    SetResponseHeaders specifies a mapping of HTTP Header to be added globally to all managed routes and pomerium's authenticate service. See <a href="https://www.pomerium.com/docs/reference/set-response-headers">Set Response Headers</a>
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>ssh</code>&#160;&#160;
                    <strong>object</strong>&#160;
                    (<a href="#ssh">ssh</a>)
                </p>
                <p>
                    SSH sets the ssh settings.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>storage</code>&#160;&#160;
                    <strong>object</strong>&#160;
                    (<a href="#storage">storage</a>)
                </p>
                <p>
                    Storage defines persistent storage for sessions and other data. See <a href="https://www.pomerium.com/docs/internals/data-storage">Storage</a> for details. If no storage is specified, Pomerium would use a transient in-memory storage (not recommended for production).
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>timeouts</code>&#160;&#160;
                    <strong>object</strong>&#160;
                    (<a href="#timeouts">timeouts</a>)
                </p>
                <p>
                    Timeout specifies the <a href="https://www.pomerium.com/docs/reference/global-timeouts">global timeouts</a> for all routes.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>useProxyProtocol</code>&#160;&#160;
                    <strong>boolean</strong>&#160;
                </p>
                <p>
                    UseProxyProtocol enables <a href="https://www.pomerium.com/docs/reference/use-proxy-protocol">PROXY protocol</a> support.
                </p>
            </td>
        </tr>
    </tbody>
</table>

### `authenticate`

Authenticate sets authenticate service parameters. If not specified, a Pomerium-hosted authenticate service would be used.

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>url</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (uri)
                </p>
                <p>
                    <strong>Required.</strong>&#160;
                    AuthenticateURL is a dedicated domain URL the non-authenticated persons would be referred to. <p><ul> <li>You do not need to create a dedicated <code>Ingress</code> for this virtual route, as it is handled by Pomerium internally. </li> <li>You do need create a secret with corresponding TLS certificate for this route and reference it via <a href="#prop-certificates"><code>certificates</code></a>. If you use <code>cert-manager</code> with <code>HTTP01</code> challenge, you may use <code>pomerium</code> <code>ingressClass</code> to solve it.</li> </ul></p>
                </p>
                Format: an URI as parsed by Golang net/url.ParseRequestURI.
            </td>
        </tr>
    </tbody>
</table>

### `certificateAutoProvision`

CertificateAutoProvision sets the certificate auto provision settings. This is a fallback for routes that are not defined via Ingress or Gateway resources. When configured, cert-manager certificate resources will be created for any routes which have no matching TLS certificate.

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>clusterIssuer</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    The cert-manager ClusterIssuer that will be used for new certificates. Certificates will be created in the same namespace as the controller pod.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>issuer</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (namespace/name)
                </p>
                <p>
                    The cert-manager Issuer that will be used for new certificates. Certificates will be created in the same namespace as the Issuer.
                </p>
                Format: reference to Kubernetes resource with namespace prefix: <code>namespace/name</code> format.
            </td>
        </tr>
    </tbody>
</table>

### `circuitBreakerThresholds`

CircuitBreakerThresholds sets the circuit breaker thresholds settings.

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>maxConnectionPools</code>&#160;&#160;
                    <strong>integer</strong>&#160;
                </p>
                <p>
                    MaxConnectionPools sets the maximum number of connection pools per cluster that Envoy will concurrently support at once. If not specified, the default is unlimited. Set this for clusters which create a large number of connection pools.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>maxConnections</code>&#160;&#160;
                    <strong>integer</strong>&#160;
                </p>
                <p>
                    MaxConnections sets the maximum number of connections that Envoy will make to the upstream cluster. If not specified, the default is 1024.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>maxPendingRequests</code>&#160;&#160;
                    <strong>integer</strong>&#160;
                </p>
                <p>
                    MaxPendingRequests sets the maximum number of pending requests that Envoy will allow to the upstream cluster. If not specified, the default is 1024. This limit is applied as a connection limit for non-HTTP traffic.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>maxRequests</code>&#160;&#160;
                    <strong>integer</strong>&#160;
                </p>
                <p>
                    MaxRequests sets the maximum number of parallel requests that Envoy will make to the upstream cluster. If not specified, the default is 1024. This limit does not apply to non-HTTP traffic.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>maxRetries</code>&#160;&#160;
                    <strong>integer</strong>&#160;
                </p>
                <p>
                    MaxRetries sets the maximum number of parallel retries that Envoy will allow to the upstream cluster. If not specified, the default is 3.
                </p>
            </td>
        </tr>
    </tbody>
</table>

### `cookie`

Cookie defines Pomerium session cookie options.

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>domain</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    Domain defaults to the same host that set the cookie. If you specify the domain explicitly, then subdomains would also be included.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>expire</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (duration)
                </p>
                <p>
                    Expire sets cookie and Pomerium session expiration time. Once session expires, users would have to re-login. If you change this parameter, existing sessions are not affected. <p>See <a href="https://www.pomerium.com/docs/enterprise/about#session-management">Session Management</a> (Enterprise) for a more fine-grained session controls.</p> <p>Defaults to 14 hours.</p>
                </p>
                Format: a duration string like "22s" as parsed by Golang time.ParseDuration.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>httpOnly</code>&#160;&#160;
                    <strong>boolean</strong>&#160;
                </p>
                <p>
                    HTTPOnly if set to <code>false</code>, the cookie would be accessible from within the JavaScript. Defaults to <code>true</code>.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>name</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    Name sets the Pomerium session cookie name. Defaults to <code>_pomerium</code>
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>sameSite</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    SameSite sets the SameSite option for cookies. Defaults to <code></code>.
                </p>
            </td>
        </tr>
    </tbody>
</table>

### `dataBroker`

DataBroker sets the databroker settings.

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>clusterLeaderId</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    ClusterLeaderID defines the cluster leader in a clustered databroker.
                </p>
            </td>
        </tr>
    </tbody>
</table>

### `dns`

DNS sets the dns settings.

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>failureRefreshRate</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (duration)
                </p>
                <p>
                    FailureRefreshRate is the rate at which DNS lookups are refreshed when requests are failing.
                </p>
                Format: a duration string like "22s" as parsed by Golang time.ParseDuration.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>lookupFamily</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    LookupFamily is the DNS IP address resolution policy.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>queryTimeout</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (duration)
                </p>
                <p>
                    QueryTimeout is the amount of time each name server is given to respond to a query on the first try of any given server.
                </p>
                Format: a duration string like "22s" as parsed by Golang time.ParseDuration.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>queryTries</code>&#160;&#160;
                    <strong>integer</strong>&#160;
                </p>
                <p>
                    QueryTries is the maximum number of query attempts the resolver will make before giving up. Each attempt may use a different name server.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>refreshRate</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (duration)
                </p>
                <p>
                    RefreshRate is the rate at which DNS lookups are refreshed.
                </p>
                Format: a duration string like "22s" as parsed by Golang time.ParseDuration.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>udpMaxQueries</code>&#160;&#160;
                    <strong>integer</strong>&#160;
                </p>
                <p>
                    UDPMaxQueries caps the number of UDP based DNS queries on a single port.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>useTcp</code>&#160;&#160;
                    <strong>boolean</strong>&#160;
                </p>
                <p>
                    UseTCP uses TCP for all DNS queries instead of the default protocol UDP.
                </p>
            </td>
        </tr>
    </tbody>
</table>

### `downstreamMtls`

DownstreamMTLS sets the <a href="https://www.pomerium.com/docs/reference/downstream-mtls-settings">Downstream MTLS Settings</a>.

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>ca</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (byte)
                </p>
                <p>
                    CA is a bundle of PEM-encoded X.509 certificates that will be treated as trust anchors when verifying client certificates.
                </p>
                Format: base64 encoded binary data.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>caSecret</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (namespace/name)
                </p>
                <p>
                    CASecret is a reference to a secret containing the CA. The key should be ca.crt.
                </p>
                Format: reference to Kubernetes resource with namespace prefix: <code>namespace/name</code> format.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>crl</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (byte)
                </p>
                <p>
                    CRL is a bundle of PEM-encoded certificate revocation lists to be consulted during certificate validation.
                </p>
                Format: base64 encoded binary data.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>crlSecret</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (namespace/name)
                </p>
                <p>
                    CRLSecret is a reference to a secret containing the CRL. The key should be ca.crl.
                </p>
                Format: reference to Kubernetes resource with namespace prefix: <code>namespace/name</code> format.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>enforcement</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    Enforcement controls Pomerium's behavior when a client does not present a trusted client certificate.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>matchSubjectAltNames</code>&#160;&#160;
                    <strong>object</strong>&#160;
                    (<a href="#matchsubjectaltnames">matchSubjectAltNames</a>)
                </p>
                <p>
                    Match Subject Alt Names can be used to add an additional constraint when validating client certificates.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>maxVerifyDepth</code>&#160;&#160;
                    <strong>integer</strong>&#160;
                </p>
                <p>
                    MaxVerifyDepth sets a limit on the depth of a certificate chain presented by the client.
                </p>
            </td>
        </tr>
    </tbody>
</table>

### `enterprise`

Enterprise options for the embedded enterprise console.

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>administrators</code>&#160;&#160;
                    <strong>[]string</strong>&#160;
                </p>
                <p>
                    A list of user IDs or email addresses to make administrators.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>analyticsCollectInterval</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (duration)
                </p>
                <p>
                    The period for analytics data collection and export to the cloud.
                </p>
                Format: a duration string like "22s" as parsed by Golang time.ParseDuration.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>analyticsUrl</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (uri)
                </p>
                <p>
                    The analytics URL.
                </p>
                Format: an URI as parsed by Golang net/url.ParseRequestURI.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>audiences</code>&#160;&#160;
                    <strong>[]string</strong>&#160;
                </p>
                <p>
                    A list of audiences for verifying the signing key.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>authenticateServiceUrl</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (uri)
                </p>
                <p>
                    The URL for the authenticate service.
                </p>
                Format: an URI as parsed by Golang net/url.ParseRequestURI.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>bootstrapServiceAccount</code>&#160;&#160;
                    <strong>boolean</strong>&#160;
                </p>
                <p>
                    When true, create the bootstrap service account in the database.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>cacheDirectory</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    The directory to store cache data.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>changesetRequiredApprovalCount</code>&#160;&#160;
                    <strong>integer</strong>&#160;
                </p>
                <p>
                    How many approvals are required to deploy a changeset.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>customerId</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    The customer ID.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>dangerouslyDisableAllNamespaceChecks</code>&#160;&#160;
                    <strong>boolean</strong>&#160;
                </p>
                <p>
                    Disables all namespace checks.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>databaseEncryptionKeyFile</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    A file containing the base64-encoded database encryption key.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>databaseEncryptionKeyRawFile</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    A file containing the raw database encryption key.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>databrokerServiceUrls</code>&#160;&#160;
                    <strong>[]string</strong>&#160;
                </p>
                <p>
                    The databroker service URLs.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>debugAddress</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    The address to expose pprof debug endpoints.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>debugConfigDump</code>&#160;&#160;
                    <strong>boolean</strong>&#160;
                </p>
                <p>
                    Dumps the databroker configuration. This is a debug option to be used only when specified by Pomerium Support.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>directoryProvider</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    The directory provider for directory sync.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>directoryProviderRefreshInterval</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (duration)
                </p>
                <p>
                    The directory provider refresh interval.
                </p>
                Format: a duration string like "22s" as parsed by Golang time.ParseDuration.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>directoryProviderRefreshTimeout</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (duration)
                </p>
                <p>
                    The directory provider refresh timeout.
                </p>
                Format: a duration string like "22s" as parsed by Golang time.ParseDuration.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>disableFeedbackWidget</code>&#160;&#160;
                    <strong>boolean</strong>&#160;
                </p>
                <p>
                    Disables the feedback widget.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>disableRemoteDiagnostics</code>&#160;&#160;
                    <strong>boolean</strong>&#160;
                </p>
                <p>
                    Disables remote diagnostics.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>enableSessionRecordingQuerierCache</code>&#160;&#160;
                    <strong>boolean</strong>&#160;
                </p>
                <p>
                    Indexes remote session recording metadata locally for more efficient querying.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>licenseKeyValidateOffline</code>&#160;&#160;
                    <strong>boolean</strong>&#160;
                </p>
                <p>
                    Validates the license key offline, without contacting the license server.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>logLevel</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    The enterprise console log level. Defaults to info.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>metricsAddress</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    The address to expose console metrics in Prometheus format.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>overrideCertificateName</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    Overrides the certificate name used for the databroker connection.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>prometheusDataDirectory</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    The path to Prometheus data.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>prometheusListenAddress</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    The address the embedded Prometheus listens on, as host:port.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>prometheusScrapeInterval</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (duration)
                </p>
                <p>
                    The Prometheus scrape frequency.
                </p>
                Format: a duration string like "22s" as parsed by Golang time.ParseDuration.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>secret</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (namespace/name)
                </p>
                <p>
                    Secret containing enterprise specific parameters. Supported keys: - database_encryption_key - database_url - directory_provider_options - license_key - prometheus_url - session_recording_options
                </p>
                Format: reference to Kubernetes resource with namespace prefix: <code>namespace/name</code> format.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>sharedSecretFile</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    A file containing the base64-encoded shared secret.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>sharedSecretRawFile</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    A file containing the raw shared secret.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>signingKeyFile</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    A file containing the base64-encoded signing key.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>signingKeyRawFile</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    A file containing the raw signing key.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>tlsCertificateAuthoritySecret</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (namespace/name)
                </p>
                <p>
                    Secret containing the enterprise TLS certificate authority.
                </p>
                Format: reference to Kubernetes resource with namespace prefix: <code>namespace/name</code> format.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>tlsDerive</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    Derives the TLS certificate for this domain name from the shared secret.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>tlsInsecureSkipVerify</code>&#160;&#160;
                    <strong>boolean</strong>&#160;
                </p>
                <p>
                    Disables remote hosts' TLS certificate chain and hostname checks.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>tlsSecret</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (namespace/name)
                </p>
                <p>
                    Secret containing the enterprise TLS certificate.
                </p>
                Format: reference to Kubernetes resource with namespace prefix: <code>namespace/name</code> format.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>url</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (uri)
                </p>
                <p>
                    The URL to host the enterprise console at. The enterprise console is only enabled when this is set.
                </p>
                Format: an URI as parsed by Golang net/url.ParseRequestURI.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>useStaticAssets</code>&#160;&#160;
                    <strong>boolean</strong>&#160;
                </p>
                <p>
                    When false, forwards static requests to localhost:3000. Defaults to true.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>validationMode</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    How much validation to perform. Defaults to static.
                </p>
            </td>
        </tr>
    </tbody>
</table>

### `file`

File specifies file storage options.

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>path</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    <strong>Required.</strong>&#160;
                    Path defines the local file system path to store data.
                </p>
            </td>
        </tr>
    </tbody>
</table>

### `identityProvider`

IdentityProvider configure single-sign-on authentication and user identity details by integrating with your <a href="https://www.pomerium.com/docs/identity-providers/">Identity Provider</a>

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>provider</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    <strong>Required.</strong>&#160;
                    Provider is the short-hand name of a built-in OpenID Connect (oidc) identity provider to be used for authentication. To use a generic provider, set to <code>oidc</code>.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>refreshDirectory</code>&#160;&#160;
                    <strong>object</strong>&#160;
                    (<a href="#refreshdirectory">refreshDirectory</a>)
                </p>
                <p>
                    RefreshDirectory is no longer supported, please see <a href="https://docs.pomerium.com/docs/overview/upgrading#idp-directory-sync">Upgrade Guide</a>.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>requestParams</code>&#160;&#160;
                    <strong>map[string]string</strong>
                </p>
                <p>
                    RequestParams to be added as part of a sign-in request using OAuth2 code flow.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>requestParamsSecret</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (namespace/name)
                </p>
                <p>
                    RequestParamsSecret is a reference to a secret for additional parameters you'd prefer not to provide in plaintext.
                </p>
                Format: reference to Kubernetes resource with namespace prefix: <code>namespace/name</code> format.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>scopes</code>&#160;&#160;
                    <strong>[]string</strong>&#160;
                </p>
                <p>
                    Scopes Identity provider scopes correspond to access privilege scopes as defined in Section 3.3 of OAuth 2.0 RFC6749.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>secret</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (namespace/name)
                </p>
                <p>
                    Secret containing IdP provider specific parameters. and must contain at least <code>client_id</code> and <code>client_secret</code> values.
                </p>
                Format: reference to Kubernetes resource with namespace prefix: <code>namespace/name</code> format.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>serviceAccountFromSecret</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    ServiceAccountFromSecret is no longer supported, see <a href="https://docs.pomerium.com/docs/overview/upgrading#idp-directory-sync">Upgrade Guide</a>.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>url</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (uri)
                </p>
                <p>
                    URL is the base path to an identity provider's OpenID connect discovery document. See <a href="https://pomerium.com/docs/identity-providers">Identity Providers</a> guides for details.
                </p>
                Format: an URI as parsed by Golang net/url.ParseRequestURI.
            </td>
        </tr>
    </tbody>
</table>

### `identityProviders`

JWTIdentityProvider declares an identity provider whose JWTs are accepted as bearer tokens on routes with <code>bearerTokenFormat: jwt</code>. It is meant for non-interactive workloads that already hold a JWT - Kubernetes projected ServiceAccount tokens, GitHub Actions OIDC tokens, SPIFFE JWT-SVIDs - and does not replace the interactive single-sign-on <code>identityProvider</code>. Authorization on the verified claims is left to policy (<code>claim/...</code>).

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>audiences</code>&#160;&#160;
                    <strong>[]string</strong>&#160;
                </p>
                <p>
                    <strong>Required.</strong>&#160;
                    Audiences accepted on tokens from this provider. At least one of them must appear in the token's <code>aud</code> claim. Matching is fail-closed: a provider with no audiences would reject every token.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>issuer</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    <strong>Required.</strong>&#160;
                    Issuer is the <code>iss</code> claim tokens must carry, and must be unique across providers. It is also where the signing keys are fetched from, unless <code>jwksUrl</code> is set. <p> The special value <code>kubernetes:///</code> selects the API server of the cluster Pomerium runs in: the actual issuer and JWKS URL are read from Pomerium's own ServiceAccount token at runtime, so tokens projected by this cluster verify without naming the issuer here. </p>
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>jwksUrl</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (uri)
                </p>
                <p>
                    JWKSURL, when set, skips OpenID Connect discovery and fetches the signing keys from this URL directly. Useful when the issuer URL is not routable from Pomerium. It must not be set together with a <code>kubernetes:///</code> issuer, as the JWKS URL is then the API server's own endpoint.
                </p>
                Format: an URI as parsed by Golang net/url.ParseRequestURI.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>supportedAlgs</code>&#160;&#160;
                    <strong>[]string</strong>&#160;
                </p>
                <p>
                    SupportedAlgs is the allowlist of JWT signing algorithms. Defaults to <code>RS256</code>, <code>ES256</code> and <code>EdDSA</code>. Symmetric (<code>HS*</code>) algorithms and <code>none</code> are not accepted.
                </p>
            </td>
        </tr>
    </tbody>
</table>

### `matchSubjectAltNames`

Match Subject Alt Names can be used to add an additional constraint when validating client certificates.

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>dns</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>email</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>ipAddress</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>uri</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>userPrincipalName</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                </p>
            </td>
        </tr>
    </tbody>
</table>

### `oidcBridge`

OIDCBridge configures the default OIDC bridge settings for all routes. A route may override these settings entirely with the oidc_bridge, oidc_bridge_redirect_uris and oidc_bridge_secret Ingress annotations.

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>enabled</code>&#160;&#160;
                    <strong>boolean</strong>&#160;
                </p>
                <p>
                    Enabled controls whether the OIDC bridge feature is enabled for all routes.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>redirectUris</code>&#160;&#160;
                    <strong>[]string</strong>&#160;
                </p>
                <p>
                    List of allowed redirect_uris. By default allows any subpath of the configured route's `to` address.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>secretRef</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (namespace/name)
                </p>
                <p>
                    SecretRef references a `namespace/name` secret with the "client_secret" key, which is the client secret to use for upstream applications that do not support public clients / PKCE.
                </p>
                Format: reference to Kubernetes resource with namespace prefix: <code>namespace/name</code> format.
            </td>
        </tr>
    </tbody>
</table>

### `otel`

OTEL sets the <a href="https://www.pomerium.com/docs/reference/tracing">OpenTelemetry Tracing</a>.

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>bspMaxExportBatchSize</code>&#160;&#160;
                    <strong>integer</strong>&#160;
                </p>
                <p>
                    BSPMaxExportBatchSize sets the maximum number of spans to export in a single batch
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>bspScheduleDelay</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (duration)
                </p>
                <p>
                    BSPScheduleDelay sets interval between two consecutive exports
                </p>
                Format: a duration string like "22s" as parsed by Golang time.ParseDuration.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>endpoint</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    <strong>Required.</strong>&#160;
                    An OTLP/gRPC or OTLP/HTTP base endpoint URL with optional port.<br/>Example: `http://localhost:4318`
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>headers</code>&#160;&#160;
                    <strong>map[string]string</strong>
                </p>
                <p>
                    Extra headers
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>logLevel</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    LogLevel sets the log level for the OpenTelemetry SDK.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>protocol</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    <strong>Required.</strong>&#160;
                    Valid values are `"grpc"` or `"http/protobuf"`.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>resourceAttributes</code>&#160;&#160;
                    <strong>map[string]string</strong>
                </p>
                <p>
                    ResourceAttributes sets the additional attributes to be added to the trace.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>sampling</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    Sampling sets sampling probability between [0, 1].
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>timeout</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (duration)
                </p>
                <p>
                    Export request timeout duration
                </p>
                Format: a duration string like "22s" as parsed by Golang time.ParseDuration.
            </td>
        </tr>
    </tbody>
</table>

### `postgres`

Postgres specifies PostgreSQL database connection parameters

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>caSecret</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (namespace/name)
                </p>
                <p>
                    CASecret should refer to a k8s secret with key <code>ca.crt</code> containing CA certificate that, if specified, would be used to populate <code>sslrootcert</code> parameter of the connection string.
                </p>
                Format: reference to Kubernetes resource with namespace prefix: <code>namespace/name</code> format.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>secret</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (namespace/name)
                </p>
                <p>
                    <strong>Required.</strong>&#160;
                    Secret specifies a name of a Secret that must contain <code>connection</code> key. See <a href="https://www.postgresql.org/docs/current/libpq-connect.html#LIBPQ-CONNSTRING">DSN Format and Parameters</a>. Do not set <code>sslrootcert</code>, <code>sslcert</code> and <code>sslkey</code> via connection string, use <code>tlsSecret</code> and <code>caSecret</code> CRD options instead.
                </p>
                Format: reference to Kubernetes resource with namespace prefix: <code>namespace/name</code> format.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>tlsSecret</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (namespace/name)
                </p>
                <p>
                    TLSSecret should refer to a k8s secret of type <code>kubernetes.io/tls</code> and allows to specify an optional client certificate and key, by constructing <code>sslcert</code> and <code>sslkey</code> connection string <a href="https://www.postgresql.org/docs/current/libpq-connect.html#LIBPQ-PARAMKEYWORDS"> parameter values</a>.
                </p>
                Format: reference to Kubernetes resource with namespace prefix: <code>namespace/name</code> format.
            </td>
        </tr>
    </tbody>
</table>

### `refreshDirectory`

RefreshDirectory is no longer supported, please see <a href="https://docs.pomerium.com/docs/overview/upgrading#idp-directory-sync">Upgrade Guide</a>.

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>interval</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (duration)
                </p>
                <p>
                    <strong>Required.</strong>&#160;
                    interval is the time that pomerium will sync your IDP directory.
                </p>
                Format: a duration string like "22s" as parsed by Golang time.ParseDuration.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>timeout</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (duration)
                </p>
                <p>
                    <strong>Required.</strong>&#160;
                    timeout is the maximum time allowed each run.
                </p>
                Format: a duration string like "22s" as parsed by Golang time.ParseDuration.
            </td>
        </tr>
    </tbody>
</table>

### `ssh`

SSH sets the ssh settings.

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>hostKeySecrets</code>&#160;&#160;
                    <strong>[]string</strong>&#160;
                </p>
                <p>
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>twoPersonApprovalRequestTimeout</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (duration)
                </p>
                <p>
                </p>
                Format: a duration string like "22s" as parsed by Golang time.ParseDuration.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>userCaKeySecret</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                </p>
            </td>
        </tr>
    </tbody>
</table>

### `storage`

Storage defines persistent storage for sessions and other data. See <a href="https://www.pomerium.com/docs/internals/data-storage">Storage</a> for details. If no storage is specified, Pomerium would use a transient in-memory storage (not recommended for production).

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>file</code>&#160;&#160;
                    <strong>object</strong>&#160;
                    (<a href="#file">file</a>)
                </p>
                <p>
                    File specifies file storage options.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>postgres</code>&#160;&#160;
                    <strong>object</strong>&#160;
                    (<a href="#postgres">postgres</a>)
                </p>
                <p>
                    Postgres specifies PostgreSQL database connection parameters
                </p>
            </td>
        </tr>
    </tbody>
</table>

### `timeouts`

Timeout specifies the <a href="https://www.pomerium.com/docs/reference/global-timeouts">global timeouts</a> for all routes.

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>idle</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (duration)
                </p>
                <p>
                    Idle specifies the time at which a downstream or upstream connection will be terminated if there are no active streams.
                </p>
                Format: a duration string like "22s" as parsed by Golang time.ParseDuration.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>read</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (duration)
                </p>
                <p>
                    Read specifies the amount of time for the entire request stream to be received from the client.
                </p>
                Format: a duration string like "22s" as parsed by Golang time.ParseDuration.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>write</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (duration)
                </p>
                <p>
                    Write specifies max stream duration is the maximum time that a stream’s lifetime will span. An HTTP request/response exchange fully consumes a single stream. Therefore, this value must be greater than read_timeout as it covers both request and response time.
                </p>
                Format: a duration string like "22s" as parsed by Golang time.ParseDuration.
            </td>
        </tr>
    </tbody>
</table>
## Status

PomeriumStatus represents configuration and Ingress status.

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>certificateAutoProvisionStatus</code>&#160;&#160;
                    <strong>object</strong>&#160;
                    (<a href="#certificateautoprovisionstatus">certificateAutoProvisionStatus</a>)
                </p>
                <p>
                    Status of certificate auto provisioning.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>ingress</code>&#160;&#160;
                    <strong>map[string]</strong>
                    <a href="#ingress">ingress</a>
                </p>
                <p>
                    Routes provide per-Ingress status.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>settingsStatus</code>&#160;&#160;
                    <strong>object</strong>&#160;
                    (<a href="#settingsstatus">settingsStatus</a>)
                </p>
                <p>
                    SettingsStatus represent most recent main configuration reconciliation status.
                </p>
            </td>
        </tr>
    </tbody>
</table>

### `certificateAutoProvisionStatus`

Status of certificate auto provisioning.

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>dataBrokerLastUpdated</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (date-time)
                </p>
                <p>
                </p>
                Format: a date time string like "2014-12-15T19:30:20.000Z" as defined by date-time in RFC3339.
            </td>
        </tr>
    </tbody>
</table>

### `ingress`

ResourceStatus represents the outcome of the latest attempt to reconcile relevant Kubernetes resource with Pomerium.

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>error</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    Error that prevented latest observedGeneration to be synchronized with Pomerium.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>observedAt</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (date-time)
                </p>
                <p>
                    ObservedAt is when last reconciliation attempt was made.
                </p>
                Format: a date time string like "2014-12-15T19:30:20.000Z" as defined by date-time in RFC3339.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>observedGeneration</code>&#160;&#160;
                    <strong>integer</strong>&#160;
                </p>
                <p>
                    ObservedGeneration represents the <code>.metadata.generation</code> that was last presented to Pomerium.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>reconciled</code>&#160;&#160;
                    <strong>boolean</strong>&#160;
                </p>
                <p>
                    <strong>Required.</strong>&#160;
                    Reconciled is whether this object generation was successfully synced with pomerium.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>warnings</code>&#160;&#160;
                    <strong>[]string</strong>&#160;
                </p>
                <p>
                    Warnings while parsing the resource.
                </p>
            </td>
        </tr>
    </tbody>
</table>

### `settingsStatus`

SettingsStatus represent most recent main configuration reconciliation status.

<table>
    <thead>
    </thead>
    <tbody>
        <tr>
            <td>
                <p>
                <code>error</code>&#160;&#160;
                    <strong>string</strong>&#160;
                </p>
                <p>
                    Error that prevented latest observedGeneration to be synchronized with Pomerium.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>observedAt</code>&#160;&#160;
                    <strong>string</strong>&#160;
                    (date-time)
                </p>
                <p>
                    ObservedAt is when last reconciliation attempt was made.
                </p>
                Format: a date time string like "2014-12-15T19:30:20.000Z" as defined by date-time in RFC3339.
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>observedGeneration</code>&#160;&#160;
                    <strong>integer</strong>&#160;
                </p>
                <p>
                    ObservedGeneration represents the <code>.metadata.generation</code> that was last presented to Pomerium.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>reconciled</code>&#160;&#160;
                    <strong>boolean</strong>&#160;
                </p>
                <p>
                    <strong>Required.</strong>&#160;
                    Reconciled is whether this object generation was successfully synced with pomerium.
                </p>
            </td>
        </tr>
        <tr>
            <td>
                <p>
                <code>warnings</code>&#160;&#160;
                    <strong>[]string</strong>&#160;
                </p>
                <p>
                    Warnings while parsing the resource.
                </p>
            </td>
        </tr>
    </tbody>
</table>
