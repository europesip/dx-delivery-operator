# Troubleshooting

**English** · [Español](troubleshooting.es.md) · [README](https://github.com/europesip/dx-delivery-operator#readme)

Every resource reports what happened in its **`Ready` condition** (status, reason and message) and in **Kubernetes
events**; the one-shot resources (imports, exports, XMLAccess, WCM tasks) also have a **`phase`**. Start here:

```bash
kubectl -n <namespace> get dxconn,dxapp,dxp,dxdam,dxtheme,dxdb,dxjx      # READY and REASON columns
kubectl -n <namespace> describe <kind> <name>                           # conditions, message, history, events
kubectl -n <namespace> get events --sort-by=.lastTimestamp
kubectl -n dxop-system logs deploy/dxop-dx-delivery-operator            # Helm install
kubectl -n operators logs deploy/dx-delivery-operator                   # OLM install (namespace of the Subscription)
```

`--set logLevel=debug` (Helm) makes the log more detailed. The reasons below are the ones the code sets; the
message of the condition always carries the detail (the HTTP status, the file, the SQL error...).

## DXConnection

Every other resource waits (`Waiting`, "DXConnection dx is not ready: …") until its connection is `Ready`.

| Reason | Cause | Fix |
|---|---|---|
| `Connected` | Signed in to DX | Nothing to do |
| `SecretError` | The Secret of `portalCredentialsSecret` (or `tlsCASecret`) is missing, in another namespace, or lacks its keys | Create it in the namespace of the DXConnection with the keys `username` and `password` (the CA Secret: `ca.crt`) |
| `DXClientUnavailable` | "the DXClient licence has not been accepted": the operator was installed without accepting the HCL DXClient licence | **Helm**: `helm upgrade dxop … --set dxclient.acceptLicense=true`. **OLM / OpenShift**: add `DXCLIENT_ACCEPT_LICENSE=true` to `spec.config.env` of the Subscription (below). "DXClient not found": a custom image without `/dxclient`, use the published image |
| `ConfigError` | The CA Secret does not contain a PEM certificate | Put the certificate (or the CA chain) in PEM format under `ca.crt` |
| `LoginFailed` | "DX is not reachable": DNS, network policy, proxy or TLS (`x509: certificate signed by unknown authority`). "DX rejected the credentials (HTTP 401)": wrong user or password. "the REST login answered … and the form login failed": DX with OpenID Connect | Check `url` (scheme and host only) from inside the cluster; add `tlsCASecret` for a self-signed or private certificate; check the user in DX. With OIDC keep `dx.oidcCompatibility: true` (the default) and use a user of the DX user registry |
| `InternalURLFailed` (Ready **True**) | `internalURL` does not answer; the long requests fall back to `url` | Fix or remove `internalURL` (`http://<web-engine service>.<namespace>.svc:9080`, only when the operator runs in the same cluster as DX) |
| Event `DeprecatedField` | `credentialsSecret` or `caSecret` are used | Rename them to `portalCredentialsSecret` and `tlsCASecret` |

Accepting the licence with OLM, on an existing Subscription:

```bash
kubectl -n operators patch subscription dx-delivery-operator --type merge \
  -p '{"spec":{"config":{"env":[{"name":"DXCLIENT_ACCEPT_LICENSE","value":"true"}]}}}'
```

## Applications, pages, DAM and themes

`DXScriptApplication`, `DXPage`, `DXDamCollection` and `DXTheme` share most reasons.

| Reason | Cause | Fix |
|---|---|---|
| `Created`, `Updated`, `Restored`, `InSync`, `Verified` | Ready: pushed for the first time, pushed after a change, put back after it was deleted or edited in DX, checked and unchanged, found (`mode: Verify`) | Nothing to do |
| `Waiting` | The DXConnection is not Ready, a `dependsOn` is not ready yet (Deployment, StatefulSet, Job, DXDamCollection, DXDatabase), or a page waits for the content ID of its applications | Read the message: it names what it waits for. Normal during the first minute |
| `Suspended` | `spec.suspend: true` | Remove it to reconcile again |
| `SourceError` | The source could not be read: image not found or private (pull secret), ConfigMap missing, URL not reachable or SHA256 mismatch | Check the reference, `pullSecrets` (a `dockerconfigjson` Secret in the same namespace) and `sha256` |
| `InvalidSource` | The main HTML file (`wcm.mainHtmlFile`, default `index.html`) is not in the source, or a file is bigger than 4.5 MB (one WCM element) | A complete HTML document as the main file; split big files or serve them from the DAM ([limitations](limitations.md)) |
| `SubstitutionError` | A `substitutions` value comes from a Secret, ConfigMap or field that does not exist | Create it or fix the reference |
| `PushFailed` | DXClient could not push the application (after 5 attempts) | The message has DXClient's answer; usually rights of the user on the Script Application Library, or DX restarting |
| `DXError` | A call to the DX REST API failed (search, delete, DAM) | The message has the HTTP status; check DX and the rights of the user |
| `NotFound` | `mode: Verify` and the application is not in DX | Expected until syndication brings it; check `wcm.name` |
| `Drifted` | `driftPolicy: Report` and DX differs from the resource | Apply it again (annotation `dx.europesip.com/reconcile`) or switch to `Restore` |
| `XMLAccessFailed` (pages) | XMLAccess refused the request | The user must be a DX administrator; the message has the XMLAccess error (parent page, theme or unique name that does not exist) |
| `UploadFailed` (DAM, themes) | Upload of an asset or of a WebDAV file failed | Rights on the DAM or WebDAV; size of the file; the message has the HTTP status |
| `RenditionPending` (DAM) | DX is still creating the renditions of an image | Nothing to do: it is checked again shortly |
| `InvalidSpec`, `BaseThemeError`, `RegisterFailed` (themes) | `base.copyFiles: false` without a source; the base theme to copy has no `theme*.html`; the registration with XMLAccess failed | Fix the spec or the base theme; see [features](features.md) |
| Events `UndeployFailed`, `DeleteFailed` (and `CleanupFailed` of `DXXMLAccess`) | `deletionPolicy: Delete` could not remove the object from DX; the resource waits and retries | Fix the cause in the message, or set `deletionPolicy: Retain` to let the resource go ([Uninstall](uninstall.md)) |

## DXDatabase

| Reason | Cause | Fix |
|---|---|---|
| `Ready` | Database and owner exist; the output Secret has the connection details | Nothing to do |
| `InvalidSpec` | Engine or names not valid | Fix the spec (the message says which field) |
| `SecretError` | The output Secret (`outputSecretName`) could not be read or written | Check that no other object owns a Secret with that name; the operator needs to create Secrets in that namespace |
| `Waiting` | The administrator Secret (`dbAdminCredentialsSecret`) is missing, or is in another namespace the operator does not watch | Create it with `username` and `password`; with `dbAdminCredentialsSecretNamespace`, the operator must watch that namespace too (`watchNamespaces`) |
| `SQLError` | The server is not reachable, or it refused a statement | Check `host`/`port` and the network from the operator pod; the administrator needs to create users and databases (PostgreSQL: CREATEROLE + CREATEDB) |
| Event `DropFailed` | `deletionPolicy: Delete` could not drop the database | See the message; the resource retries |

## DXJavaExtension

| Reason | Cause | Fix |
|---|---|---|
| `ArtifactNotFound`, `RegistryError` | The artifact or tag does not exist, or the registry refused the pull | Check `ref` and `pullSecrets` |
| `InvalidArtifact` | The artifact has no WAR/JAR layers the operator understands | Build it with the annotations of [Java extensions](java-extensions.md) |
| `NamespaceNotEnabled` | The namespace lacks the label `dx.europesip.com/java-extensions=enabled` | `kubectl label namespace <ns> dx.europesip.com/java-extensions=enabled` |
| `WebhookNotActive` | The Web Engine pod was created without the init container | The operator was installed without `javaExtensions.enabled=true`, or the webhook did not answer: check the operator pod and its certificate |
| `RollingOut`, `PodPending` | The Web Engine is restarting with the extension; a pod cannot be scheduled | Wait; for `PodPending` check node resources |
| `RolloutFailed`, `RolledBack` | The Web Engine did not become ready in time (`rolloutTimeout`) and the previous version was restored | Read the init container log and the Web Engine log of the failed pod |
| `RegisterFailed` | The portlets could not be registered with XMLAccess | The message has the XMLAccess error |
| `DeliveryConflict`, `StartupVolumeMissing`, `StartupHookDisabled`, `StartupHookNotRun`, `SeedFailed` | Delivery `startupHook` problems: both modes in one namespace, the volume of the HCL chart missing, `javaExtensions.startupHook.enabled=false`, the startup script did not run | See [two delivery modes](java-extensions.md#two-delivery-modes-webhook-default-or-startup-hook) |

A Web Engine pod that is **not created** at all (Helm install, `failurePolicy: Fail`) means the webhook does not
answer: the operator pod is down or its certificate is not ready. Fix the operator, or set
`javaExtensions.webhook.failurePolicy=Ignore`.

## One-shot resources: imports, exports, XMLAccess, WCM tasks

`DXWCMLibraryImport`, `DXWCMLibraryExport`, `DXExport`, `DXXMLAccess` and `DXWCMAdminTask` run once per change and
show a `phase` (`Pending` → … → `Succeeded` or `Failed`). With `Failed`, `kubectl describe` gives the message and
the events (`Import`, `Export`, `XMLAccess`, `WCMAdminTask`) give each step. `Waiting` means the connection or
another import to the same DX goes first (imports never overlap). Run it again by changing the spec or the
annotation `dx.europesip.com/reconcile`. Details: [migration guide](migration-guide.md) and
[limitations](limitations.md).

## Asking for help

Open an issue with the *Question / feedback* or *Bug* form, and include the platform and versions, `kubectl get
<kind> <name> -o yaml` (status) and the operator log, **without credentials**.
