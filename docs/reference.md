# API reference (dx.europesip.com/v1alpha1)

[README](https://github.com/europesip/dx-delivery-operator#readme) · generated from the CRDs by `hack/gen-reference.py`

## DXConnection

DXConnection is a connection to an HCL DX server, shared by the resources of a namespace.

Short names: `dxconn`

### spec

| Field | Type | Default | Description |
|---|---|---|---|
| `caSecret` | object |  | CASecret: deprecated, use tlsCASecret (same meaning; still accepted, with a warning). |
| `caSecret.name` | string (required) |  | Name of the object. |
| `contentHandlerPath` | string | `/wps/mycontenthandler` | ContentHandlerPath of DX (default /wps/mycontenthandler). It also sets the context root: /mycontenthandler for a traditional DX installed with an empty context root (XMLAccess at /config, the login at /j_security_check). |
| `credentialsSecret` | object |  | CredentialsSecret: deprecated, use portalCredentialsSecret (same meaning; still accepted, with a warning). |
| `credentialsSecret.name` | string (required) |  | Name of the object. |
| `dxConnect` | object |  | DXConnect of DX Core (runtime core): the servlet of the Config Wizard profile that DXClient uses, for the WCM library exports and imports. Default: url, the credentials of credentialsSecret and profile wp_profile. |
| `dxConnect.cwCredentialsSecret` | object |  | CWCredentialsSecret of the Config Wizard (cw_profile) administrator ("username", "password"), named like wasCredentialsSecret so that each Secret says whose it is. Default: the credentials of the connection. |
| `dxConnect.cwCredentialsSecret.name` | string (required) |  | Name of the object. |
| `dxConnect.profileName` | string | `wp_profile` | ProfileName of the DX profile on the server (default wp_profile). |
| `dxConnect.url` | string |  | URL of DXConnect: https://<host> in Kubernetes (HAProxy routes /hcl/dxconnect to the core pod) or https://<host>:10202 on a VM. Default: spec.url. |
| `dxConnect.wasCredentialsSecret` | object |  | WASCredentialsSecret of the WebSphere administrator ("username", "password"). Default: the credentials of the connection. |
| `dxConnect.wasCredentialsSecret.name` | string (required) |  | Name of the object. |
| `insecureSkipTLSVerify` | boolean |  | InsecureSkipTLSVerify: do not verify the certificate at all (labs only). |
| `internalURL` | string |  | InternalURL: in-cluster URL of the Web Engine, without Traefik or HAProxy in between, for example http://dx-deployment-web-engine.<namespace>.svc:9080 when the operator runs in the same cluster. The long requests (WCM data module import and export, dxFileTransfer uploads and downloads) go there, so no proxy timeout cuts them (a cut import goes on inside DX and the next one would run at the same time); everything else uses url. |
| `portalCredentialsSecret` | object |  | PortalCredentialsSecret: Secret with the keys "username" and "password" of the DX portal user the operator signs in with (XMLAccess, WCM, DAM, DXClient). Script Applications need Editor access to the Script Application Library; pages (XMLAccess) and DAM need a DX administrator. Required (or the deprecated credentialsSecret). |
| `portalCredentialsSecret.name` | string (required) |  | Name of the object. |
| `resyncInterval` | string | `10m` | ResyncInterval: how often every resource that uses this connection is checked against DX, to detect and correct drift (default 10m, minimum 1m). |
| `runtime` | compose \| core | `compose` | Runtime of the DX server: compose (the Web Engine of DX Compose, default) or core (DX Core, the traditional DX 9.5 on WebSphere Application Server). On core the WCM libraries go through DXConnect (spec.dxConnect), because DX Core has no dxFileTransfer. |
| `sourceName` | string |  | SourceName: short name of this DX in the artifacts it exports (annotation com.europesip.dx.source.server and EXPORT-INFO.txt), for example wps01 or cf230; the URL goes to com.europesip.dx.source.url. Default: the name of the DXConnection. A name, not a host: internal IPs and host names are not published as the "server". |
| `tlsCASecret` | object |  | TLSCASecret: Secret with the key "ca.crt" to verify the TLS certificate of DX (a self-signed certificate or a private CA). |
| `tlsCASecret.name` | string (required) |  | Name of the object. |
| `url` | string (required) |  | URL of DX as the operator reaches it, for example https://dx.example.com (normally the public host). |
| `virtualPortalContext` | string |  | VirtualPortalContext: push Script Applications into this virtual portal. |

### status

| Field | Type | Default | Description |
|---|---|---|---|
| `conditions` | []object |  |  |
| `conditions[].lastTransitionTime` | string (required) |  | lastTransitionTime is the last time the condition transitioned from one status to another. This should be when the underlying condition changed. If that is not known, then using the time when the API field changed is acceptable. |
| `conditions[].message` | string (required) |  | message is a human readable message indicating details about the transition. This may be an empty string. |
| `conditions[].observedGeneration` | integer |  | observedGeneration represents the .metadata.generation that the condition was set based upon. For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date with respect to the current state of the instance. |
| `conditions[].reason` | string (required) |  | reason contains a programmatic identifier indicating the reason for the condition's last transition. Producers of specific condition types may define expected values and meanings for this field, and whether the values are considered a guaranteed API. The value should be a CamelCase string. This field may not be empty. |
| `conditions[].status` | True \| False \| Unknown (required) |  | status of the condition, one of True, False, Unknown. |
| `conditions[].type` | string (required) |  | type of condition in CamelCase or in foo.example.com/CamelCase. |
| `lastCheckTime` | string |  | LastCheckTime of the connection. |
| `observedGeneration` | integer |  |  |

## DXScriptApplication

DXScriptApplication is an HCL DX Script Application, kept in DX as the resource declares.

Short names: `dxapp`, `dxsa`

### spec

| Field | Type | Default | Description |
|---|---|---|---|
| `connectionRef` | object (required) |  | ConnectionRef: the DXConnection to use. |
| `connectionRef.name` | string (required) |  | Name of the object. |
| `deletionPolicy` | Retain \| Delete | `Retain` | DeletionPolicy: Retain (default) leaves the application in DX when the resource is deleted; Delete removes it (pages that use it then show an error). |
| `dependsOn` | []object |  | DependsOn: objects that must be ready first (for example the Deployment of the backend). |
| `dependsOn[].apiVersion` | string |  | APIVersion of the object, for example apps/v1 (default) or dx.europesip.com/v1alpha1. |
| `dependsOn[].kind` | Deployment \| StatefulSet \| Job \| DXScriptApplication \| DXPage \| DXDamCollection \| DXDatabase \| DXTheme \| DXWCMLibraryImport \| DXXMLAccess (required) |  | Kind: Deployment, StatefulSet, Job, DXScriptApplication, DXPage, DXDamCollection, DXDatabase, DXTheme, DXWCMLibraryImport or DXXMLAccess. |
| `dependsOn[].name` | string (required) |  | Name of the object, in the same namespace. |
| `driftPolicy` | Restore \| Report | `Restore` | DriftPolicy: Restore (default) pushes again if the application was deleted or edited in DX; Report only reports it. |
| `mode` | Push \| Verify | `Push` | Mode: Push (default) or Verify. |
| `source` | object (required) |  | Source of the built application (the content of dist/). |
| `source.configMap` | object |  | ConfigMap: every key of the ConfigMap is a file (data and binaryData). Handy for small applications: a ConfigMap and its Secret are limited to 1 MiB. Keys cannot contain "/", so a key "assets__app.js" becomes the file "assets/app.js". |
| `source.configMap.name` | string (required) |  | Name of the ConfigMap. |
| `source.image` | object |  | Image: an OCI image (a "bundle image") that carries the files. The operator reads its layers directly from the registry: nothing runs in the cluster. Use a digest (repo@sha256:...) for immutable deployments. |
| `source.image.path` | string | `/app` | Path inside the image where the files are (default /app). With the default and nothing under /app, the only top-level folder with files that is not part of an operating system is used (for example /export). |
| `source.image.pullSecrets` | []object |  | PullSecrets: Secrets of type kubernetes.io/dockerconfigjson for a private registry. |
| `source.image.pullSecrets[].name` | string (required) |  | Name of the object. |
| `source.image.ref` | string (required) |  | Reference of the image, for example ghcr.io/acme/my-app:1.2.0 or ghcr.io/acme/my-app@sha256:... |
| `source.url` | object |  | URL: a .tar.gz, .tgz or .zip archive downloaded over HTTP(S), for example a CI artifact or a GitHub release asset. |
| `source.url.path` | string |  | Path inside the archive where the files are (default: the root). |
| `source.url.sha256` | string |  | SHA256 of the archive (hex). Recommended: the download is rejected if it does not match, and the operator only downloads it again when this value changes. |
| `source.url.url` | string (required) |  | URL of a .tar.gz, .tgz or .zip archive. |
| `substitutions` | []object |  | Substitutions of ${NAME} placeholders in the text files. |
| `substitutions[].name` | string (required) |  | Name of the placeholder: ${NAME} in the files. |
| `substitutions[].value` | string |  | Value, as is. |
| `substitutions[].valueFrom` | object |  | ValueFrom: a key of a ConfigMap or a Secret, or the URL of an asset of a DXDamCollection (which then becomes a dependency). |
| `substitutions[].valueFrom.configMapKeyRef` | object |  | ConfigMapKeySelector selects a key of a ConfigMap in the same namespace. |
| `substitutions[].valueFrom.configMapKeyRef.key` | string (required) |  |  |
| `substitutions[].valueFrom.configMapKeyRef.name` | string (required) |  |  |
| `substitutions[].valueFrom.damAsset` | object |  | DAMAsset: the URL of an asset of a DXDamCollection in the same namespace. |
| `substitutions[].valueFrom.damAsset.asset` | string (required) |  | Asset: file name of the asset in the collection. |
| `substitutions[].valueFrom.damAsset.collection` | string (required) |  | Collection: name of the DXDamCollection resource. |
| `substitutions[].valueFrom.secretKeyRef` | object |  | SecretKeyRef: remember that the value ends up in a file every visitor can download. |
| `substitutions[].valueFrom.secretKeyRef.key` | string (required) |  |  |
| `substitutions[].valueFrom.secretKeyRef.name` | string (required) |  |  |
| `suspend` | boolean |  | Suspend: stop reconciling (nothing is pushed or checked). |
| `wcm` | object |  | WCM settings. |
| `wcm.mainHtmlFile` | string | `index.html` | MainHTMLFile of the application (default index.html). |
| `wcm.name` | string |  | Name of the WCM content: the key that makes a push an update. Default: the name of the resource. Do not change it after the first push (a new name creates a second application). |
| `wcm.projectContext` | string |  | ProjectContext: push into this WCM project instead of publishing at once (the project must exist). |
| `wcm.adopt` | boolean |  | Adopt: when the resource has no content ID yet and a Script Application with the same WCM name already exists in DX (created by hand, by DX Transfer Studio or by an import), take it and update it instead of failing with "An item already exists". Default false: an existing item is never touched unless you say so. |
| `wcm.siteArea` | string | `Script Application Library/Script Applications/` | SiteArea where it is created (default "Script Application Library/Script Applications/"). |
| `wcm.title` | string |  | Title shown in DX (default: the WCM name). |

### status

| Field | Type | Default | Description |
|---|---|---|---|
| `appliedHash` | string |  | AppliedHash: hash of everything pushed (files after substitutions and WCM settings). |
| `conditions` | []object |  |  |
| `conditions[].lastTransitionTime` | string (required) |  | lastTransitionTime is the last time the condition transitioned from one status to another. This should be when the underlying condition changed. If that is not known, then using the time when the API field changed is acceptable. |
| `conditions[].message` | string (required) |  | message is a human readable message indicating details about the transition. This may be an empty string. |
| `conditions[].observedGeneration` | integer |  | observedGeneration represents the .metadata.generation that the condition was set based upon. For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date with respect to the current state of the instance. |
| `conditions[].reason` | string (required) |  | reason contains a programmatic identifier indicating the reason for the condition's last transition. Producers of specific condition types may define expected values and meanings for this field, and whether the values are considered a guaranteed API. The value should be a CamelCase string. This field may not be empty. |
| `conditions[].status` | True \| False \| Unknown (required) |  | status of the condition, one of True, False, Unknown. |
| `conditions[].type` | string (required) |  | type of condition in CamelCase or in foo.example.com/CamelCase. |
| `contentId` | string |  | ContentID of the application in WCM. |
| `files` | integer |  | Files and Size of the last push. |
| `history` | []object |  | History of the last pushes (newest first, at most 10): to go back, set the source of one of them. |
| `history[].reason` | string (required) |  |  |
| `history[].sourceRevision` | string (required) |  |  |
| `history[].time` | string (required) |  |  |
| `lastCheckTime` | string |  |  |
| `lastPushTime` | string |  | LastPushTime and LastCheckTime. |
| `observedGeneration` | integer |  |  |
| `size` | string |  |  |
| `sourceRevision` | string |  | SourceRevision: digest of the source that was pushed (image digest, ConfigMap hash or archive SHA256). |
| `wcmLastModified` | string |  | WCMLastModified: last modification date of the content in WCM after the operator's push. A different date means somebody changed it in DX. |

## DXPage

DXPage is a page of HCL DX that shows Script Applications, kept in DX as the resource declares.

Short names: `dxp`

### spec

| Field | Type | Default | Description |
|---|---|---|---|
| `access` | object |  | Access: who can see the page (default: all authenticated users). |
| `access.anonymous` | boolean |  | Anonymous: visitors who are not signed in. |
| `access.authenticated` | boolean | `True` | Authenticated: all authenticated portal users (default true). |
| `applications` | []object (required) |  | Applications shown on the page, one under the other: names of DXScriptApplication resources in the same namespace (each one in a Web Content Viewer). They become dependencies of the page. |
| `applications[].name` | string (required) |  | Name of the object. |
| `connectionRef` | object (required) |  | ConnectionRef: the DXConnection to use (its user must be a DX administrator: pages use XMLAccess). |
| `connectionRef.name` | string (required) |  | Name of the object. |
| `deletionPolicy` | Retain \| Delete | `Retain` | DeletionPolicy: Retain (default) leaves the page in DX when the resource is deleted; Delete removes it. |
| `dependsOn` | []object |  | DependsOn: other objects that must be ready first. |
| `dependsOn[].apiVersion` | string |  | APIVersion of the object, for example apps/v1 (default) or dx.europesip.com/v1alpha1. |
| `dependsOn[].kind` | Deployment \| StatefulSet \| Job \| DXScriptApplication \| DXPage \| DXDamCollection \| DXDatabase \| DXTheme \| DXWCMLibraryImport \| DXXMLAccess (required) |  | Kind: Deployment, StatefulSet, Job, DXScriptApplication, DXPage, DXDamCollection, DXDatabase, DXTheme, DXWCMLibraryImport or DXXMLAccess. |
| `dependsOn[].name` | string (required) |  | Name of the object, in the same namespace. |
| `driftPolicy` | Restore \| Report | `Restore` | DriftPolicy: Restore (default) recreates the page if it was deleted in DX; Report only reports it. |
| `friendlyName` | string |  | FriendlyName of the page in its URL (default: the name of the resource). |
| `layoutTemplate` | string | `dav:fs-type1/themes/Portal8.5/layout-templates/1Column` | LayoutTemplate of the theme (default: the 1 column layout of the Portal 8.5 theme). |
| `ordinal` | integer |  | Ordinal of the page among its siblings (optional). |
| `parent` | string | `ibm.portal.Home` | Parent: unique name of the parent page (default ibm.portal.Home). |
| `skin` | string | `ibm.portal.85NoSkin` | Skin of the viewers (default ibm.portal.85NoSkin). |
| `suspend` | boolean |  | Suspend: stop reconciling. |
| `theme` | string |  | Theme: unique name of a theme for this page (default: inherited). |
| `titles` | object (required) |  | Titles by locale, for example {en: "Time off", es: "Vacaciones"}. |
| `uniqueName` | string |  | UniqueName of the page in DX: the key that makes an update find the same page. Default: dxop.<namespace>.<name>. Do not change it after the page is created. |

### status

| Field | Type | Default | Description |
|---|---|---|---|
| `appliedHash` | string |  | AppliedHash: hash of the settings applied with XMLAccess. |
| `conditions` | []object |  |  |
| `conditions[].lastTransitionTime` | string (required) |  | lastTransitionTime is the last time the condition transitioned from one status to another. This should be when the underlying condition changed. If that is not known, then using the time when the API field changed is acceptable. |
| `conditions[].message` | string (required) |  | message is a human readable message indicating details about the transition. This may be an empty string. |
| `conditions[].observedGeneration` | integer |  | observedGeneration represents the .metadata.generation that the condition was set based upon. For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date with respect to the current state of the instance. |
| `conditions[].reason` | string (required) |  | reason contains a programmatic identifier indicating the reason for the condition's last transition. Producers of specific condition types may define expected values and meanings for this field, and whether the values are considered a guaranteed API. The value should be a CamelCase string. This field may not be empty. |
| `conditions[].status` | True \| False \| Unknown (required) |  | status of the condition, one of True, False, Unknown. |
| `conditions[].type` | string (required) |  | type of condition in CamelCase or in foo.example.com/CamelCase. |
| `lastApplyTime` | string |  |  |
| `lastCheckTime` | string |  |  |
| `layoutHash` | string |  | LayoutHash: hash of the list of applications the layout was built for. The layout (the viewers) is only rebuilt when that list changes, so the settings people make on the page survive other updates. |
| `observedGeneration` | integer |  |  |
| `uniqueName` | string |  | UniqueName of the page in DX. |
| `url` | string |  | URL of the page (for authenticated users), when the parent is the Home page. |

## DXTheme

DXTheme is a theme of HCL DX Compose (WebDAV based), kept in DX as the resource declares.

Short names: `dxtheme`

### spec

| Field | Type | Default | Description |
|---|---|---|---|
| `base` | object |  | Base theme copied first (default: Portal 8.5). |
| `base.copyFiles` | boolean |  | CopyFiles: true (default) copies the files of the base theme first and puts the source on top; false uploads only the files of the source (a complete theme of its own), and the base is used only as the model of the registration. |
| `base.folder` | string | `Portal8.5` | Folder of the base theme in the WebDAV store (default: Portal8.5, the HCL DX Portal 8.5 theme). |
| `base.uniqueName` | string | `ibm.portal.85Theme` | UniqueName of the base theme registration (default: ibm.portal.85Theme). |
| `connectionRef` | object (required) |  | ConnectionRef: the DXConnection to use. |
| `connectionRef.name` | string (required) |  | Name of the object. |
| `deletionPolicy` | Retain \| Delete | `Retain` | DeletionPolicy: Retain (default) leaves the theme in DX when the resource is deleted; Delete removes its registration and its folder (pages that use it fall back to the default theme). |
| `dependsOn` | []object |  | DependsOn: other objects that must be ready first. |
| `dependsOn[].apiVersion` | string |  | APIVersion of the object, for example apps/v1 (default) or dx.europesip.com/v1alpha1. |
| `dependsOn[].kind` | Deployment \| StatefulSet \| Job \| DXScriptApplication \| DXPage \| DXDamCollection \| DXDatabase \| DXTheme \| DXWCMLibraryImport \| DXXMLAccess (required) |  | Kind: Deployment, StatefulSet, Job, DXScriptApplication, DXPage, DXDamCollection, DXDatabase, DXTheme, DXWCMLibraryImport or DXXMLAccess. |
| `dependsOn[].name` | string (required) |  | Name of the object, in the same namespace. |
| `description` | string |  | Description of the theme. |
| `driftPolicy` | Restore \| Report | `Restore` | DriftPolicy: Restore (default) uploads and registers it again if the theme or its folder was deleted in DX; Report only reports it. |
| `folder` | string |  | Folder of the theme in the WebDAV store (dav:fs-type1/themes/<folder>/). Default: the name of the resource. |
| `headHTML` | string |  | HeadHTML: HTML inserted before </head> in every theme template (theme.html, theme_sidenav.html and their language versions): a <style>, a <link> to a file of the source (/wps/mycontenthandler/dav/fs-type1/themes/<folder>/...), a <script>... |
| `layout` | string |  | Layout: default layout template of the theme, relative to its folder (for example layout-templates/1Column). Default: the one of the base theme, in the new folder. |
| `profile` | string |  | Profile: resource aggregation profile of the theme, relative to its folder (for example profiles/profile_europesip.json). Default: the one of the base theme. |
| `registration` | Base \| FilesOnly | `Base` | Registration: Base (default) registers the theme with XMLAccess as a copy of the base theme registration (with titles, profile, layout of this resource). FilesOnly uploads only the files to the WebDAV folder and leaves the registration to someone else: for a theme exported from another portal (DXExport parts.themes), whose own registration and skins go in with a DXXMLAccess of themes/theme-<name>.xml (keeping its object IDs and skins). |
| `source` | object |  | Source: files added to (or replacing in) the copy of the base theme, at the same paths (for example css/my.css or images/logo.png). Optional. |
| `source.configMap` | object |  | ConfigMap: every key of the ConfigMap is a file (data and binaryData). Handy for small applications: a ConfigMap and its Secret are limited to 1 MiB. Keys cannot contain "/", so a key "assets__app.js" becomes the file "assets/app.js". |
| `source.configMap.name` | string (required) |  | Name of the ConfigMap. |
| `source.image` | object |  | Image: an OCI image (a "bundle image") that carries the files. The operator reads its layers directly from the registry: nothing runs in the cluster. Use a digest (repo@sha256:...) for immutable deployments. |
| `source.image.path` | string | `/app` | Path inside the image where the files are (default /app). With the default and nothing under /app, the only top-level folder with files that is not part of an operating system is used (for example /export). |
| `source.image.pullSecrets` | []object |  | PullSecrets: Secrets of type kubernetes.io/dockerconfigjson for a private registry. |
| `source.image.pullSecrets[].name` | string (required) |  | Name of the object. |
| `source.image.ref` | string (required) |  | Reference of the image, for example ghcr.io/acme/my-app:1.2.0 or ghcr.io/acme/my-app@sha256:... |
| `source.url` | object |  | URL: a .tar.gz, .tgz or .zip archive downloaded over HTTP(S), for example a CI artifact or a GitHub release asset. |
| `source.url.path` | string |  | Path inside the archive where the files are (default: the root). |
| `source.url.sha256` | string |  | SHA256 of the archive (hex). Recommended: the download is rejected if it does not match, and the operator only downloads it again when this value changes. |
| `source.url.url` | string (required) |  | URL of a .tar.gz, .tgz or .zip archive. |
| `suspend` | boolean |  | Suspend: stop reconciling. |
| `titles` | object (required) |  | Titles by locale (for example {en: "My theme", es: "Mi tema"}). At least one. |
| `uniqueName` | string |  | UniqueName of the theme registration (default dxop.<namespace>.<name>). Pages refer to it (DXPage spec.theme). |

### status

| Field | Type | Default | Description |
|---|---|---|---|
| `appliedHash` | string |  | AppliedHash: hash of what was uploaded and registered (also kept as the theme parameter dxop.hash). |
| `conditions` | []object |  |  |
| `conditions[].lastTransitionTime` | string (required) |  | lastTransitionTime is the last time the condition transitioned from one status to another. This should be when the underlying condition changed. If that is not known, then using the time when the API field changed is acceptable. |
| `conditions[].message` | string (required) |  | message is a human readable message indicating details about the transition. This may be an empty string. |
| `conditions[].observedGeneration` | integer |  | observedGeneration represents the .metadata.generation that the condition was set based upon. For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date with respect to the current state of the instance. |
| `conditions[].reason` | string (required) |  | reason contains a programmatic identifier indicating the reason for the condition's last transition. Producers of specific condition types may define expected values and meanings for this field, and whether the values are considered a guaranteed API. The value should be a CamelCase string. This field may not be empty. |
| `conditions[].status` | True \| False \| Unknown (required) |  | status of the condition, one of True, False, Unknown. |
| `conditions[].type` | string (required) |  | type of condition in CamelCase or in foo.example.com/CamelCase. |
| `files` | integer |  | Files uploaded to the WebDAV folder. |
| `lastApplyTime` | string |  |  |
| `observedGeneration` | integer |  |  |
| `sourceRevision` | string |  | SourceRevision of the files that were added. |
| `uniqueName` | string |  | UniqueName of the registered theme. |

## DXDamCollection

DXDamCollection is a collection of the HCL DX Digital Asset Management, kept as the resource declares.

Short names: `dxdam`

### spec

| Field | Type | Default | Description |
|---|---|---|---|
| `access` | object |  | Access: who can read the assets (default: all authenticated users; anonymous for public images). |
| `access.anonymous` | boolean |  | Anonymous: visitors who are not signed in. |
| `access.authenticated` | boolean | `True` | Authenticated: all authenticated portal users (default true). |
| `collectionName` | string |  | CollectionName in the DAM (default: the name of the resource). The key that finds the same collection. |
| `connectionRef` | object (required) |  | ConnectionRef: the DXConnection to use. |
| `connectionRef.name` | string (required) |  | Name of the object. |
| `deletionPolicy` | Retain \| Delete | `Retain` | DeletionPolicy: Retain (default) leaves the collection in the DAM when the resource is deleted; Delete removes it with its assets. |
| `dependsOn` | []object |  | DependsOn: other objects that must be ready first. |
| `dependsOn[].apiVersion` | string |  | APIVersion of the object, for example apps/v1 (default) or dx.europesip.com/v1alpha1. |
| `dependsOn[].kind` | Deployment \| StatefulSet \| Job \| DXScriptApplication \| DXPage \| DXDamCollection \| DXDatabase \| DXTheme \| DXWCMLibraryImport \| DXXMLAccess (required) |  | Kind: Deployment, StatefulSet, Job, DXScriptApplication, DXPage, DXDamCollection, DXDatabase, DXTheme, DXWCMLibraryImport or DXXMLAccess. |
| `dependsOn[].name` | string (required) |  | Name of the object, in the same namespace. |
| `description` | string |  | Description of the collection. |
| `driftPolicy` | Restore \| Report | `Restore` | DriftPolicy: Restore (default) uploads again what was deleted or replaced in DX; Report only reports it. |
| `prune` | boolean |  | Prune: delete the assets of the collection that are no longer in the source (default false). |
| `source` | object (required) |  | Source of the files: every file becomes an asset, named after its path (subfolders flattened with "-"). |
| `source.configMap` | object |  | ConfigMap: every key of the ConfigMap is a file (data and binaryData). Handy for small applications: a ConfigMap and its Secret are limited to 1 MiB. Keys cannot contain "/", so a key "assets__app.js" becomes the file "assets/app.js". |
| `source.configMap.name` | string (required) |  | Name of the ConfigMap. |
| `source.image` | object |  | Image: an OCI image (a "bundle image") that carries the files. The operator reads its layers directly from the registry: nothing runs in the cluster. Use a digest (repo@sha256:...) for immutable deployments. |
| `source.image.path` | string | `/app` | Path inside the image where the files are (default /app). With the default and nothing under /app, the only top-level folder with files that is not part of an operating system is used (for example /export). |
| `source.image.pullSecrets` | []object |  | PullSecrets: Secrets of type kubernetes.io/dockerconfigjson for a private registry. |
| `source.image.pullSecrets[].name` | string (required) |  | Name of the object. |
| `source.image.ref` | string (required) |  | Reference of the image, for example ghcr.io/acme/my-app:1.2.0 or ghcr.io/acme/my-app@sha256:... |
| `source.url` | object |  | URL: a .tar.gz, .tgz or .zip archive downloaded over HTTP(S), for example a CI artifact or a GitHub release asset. |
| `source.url.path` | string |  | Path inside the archive where the files are (default: the root). |
| `source.url.sha256` | string |  | SHA256 of the archive (hex). Recommended: the download is rejected if it does not match, and the operator only downloads it again when this value changes. |
| `source.url.url` | string (required) |  | URL of a .tar.gz, .tgz or .zip archive. |
| `suspend` | boolean |  | Suspend: stop reconciling. |

### status

| Field | Type | Default | Description |
|---|---|---|---|
| `assets` | []object |  | Assets of the collection managed by the operator. |
| `assets[].id` | string (required) |  | ID of the asset in the DAM. |
| `assets[].name` | string (required) |  | Name of the asset (the file name). |
| `assets[].sha256` | string (required) |  | SHA256 of the uploaded file. |
| `assets[].url` | string |  | URL of its original rendition, relative to the DX host (usable in pages and Script Applications). |
| `collectionId` | string |  | CollectionID in the DAM. |
| `conditions` | []object |  |  |
| `conditions[].lastTransitionTime` | string (required) |  | lastTransitionTime is the last time the condition transitioned from one status to another. This should be when the underlying condition changed. If that is not known, then using the time when the API field changed is acceptable. |
| `conditions[].message` | string (required) |  | message is a human readable message indicating details about the transition. This may be an empty string. |
| `conditions[].observedGeneration` | integer |  | observedGeneration represents the .metadata.generation that the condition was set based upon. For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date with respect to the current state of the instance. |
| `conditions[].reason` | string (required) |  | reason contains a programmatic identifier indicating the reason for the condition's last transition. Producers of specific condition types may define expected values and meanings for this field, and whether the values are considered a guaranteed API. The value should be a CamelCase string. This field may not be empty. |
| `conditions[].status` | True \| False \| Unknown (required) |  | status of the condition, one of True, False, Unknown. |
| `conditions[].type` | string (required) |  | type of condition in CamelCase or in foo.example.com/CamelCase. |
| `lastSyncTime` | string |  |  |
| `observedGeneration` | integer |  |  |
| `sourceRevision` | string |  | SourceRevision that was uploaded. |

## DXDatabase

DXDatabase is a database for the backend of an application (PostgreSQL, Oracle or SQL Server), created and kept by the operator.

Short names: `dxdb`

### spec

| Field | Type | Default | Description |
|---|---|---|---|
| `adminSecret` | object |  | AdminSecret: deprecated, use dbAdminCredentialsSecret (same meaning; still accepted, with a warning). |
| `adminSecret.name` | string (required) |  | Name of the object. |
| `adminSecretNamespace` | string |  | AdminSecretNamespace: deprecated, use dbAdminCredentialsSecretNamespace. |
| `database` | string |  | Database name (default: the name of the resource, with "-" replaced by "_"). With Oracle it is the schema: a user with that name. |
| `dbAdminCredentialsSecret` | object |  | DBAdminCredentialsSecret: Secret with "username" and "password" of an administrator of the database server that can create users and databases (PostgreSQL: a superuser or CREATEROLE + CREATEDB; Oracle: CREATE USER and GRANT; SQL Server: sysadmin or dbcreator + securityadmin). In another namespace only if the operator may read it there (dbAdminCredentialsSecretNamespace). Required (or the deprecated adminSecret). |
| `dbAdminCredentialsSecret.name` | string (required) |  | Name of the object. |
| `dbAdminCredentialsSecretNamespace` | string |  | DBAdminCredentialsSecretNamespace: namespace of that Secret (default: the namespace of the resource). |
| `deletionPolicy` | Retain \| Delete | `Retain` | DeletionPolicy: Retain (default) keeps the database and the user when the resource is deleted; Delete drops them (the data is lost). |
| `engine` | PostgreSQL \| Oracle \| SQLServer | `PostgreSQL` | Engine of the server: PostgreSQL (default), Oracle or SQLServer. |
| `extensions` | []string |  | Extensions (PostgreSQL only) to create in the database, for example [pgcrypto, vector]. |
| `host` | string (required) |  | Host of the database server, for example postgres.databases.svc. |
| `oracle` | object |  | Oracle settings (required with engine Oracle). |
| `oracle.service` | string (required) |  | Service name of the pluggable database to connect to, for example FREEPDB1 or ORCLPDB1. |
| `oracle.tablespace` | string | `USERS` | Tablespace for the quota of the user (default USERS). |
| `outputSecretName` | string |  | OutputSecretName: the Secret the operator creates for the backend, with engine, username, password, host, port, database, uri and jdbcUrl. Default: <name>-db. |
| `owner` | string |  | Owner: the user that owns the database and that the backend signs in with (default: the database name). With Oracle it is always the database (schema) name. |
| `port` | integer |  | Port (default: 5432 PostgreSQL, 1521 Oracle, 1433 SQL Server). |
| `secretName` | string |  | SecretName: deprecated, use outputSecretName (same meaning; still accepted, with a warning). |
| `sqlServer` | object |  | SQLServer settings (engine SQLServer). |
| `sqlServer.encrypt` | disable \| optional \| mandatory \| strict | `mandatory` | Encrypt (TLS of the connection): disable, optional, mandatory (default) or strict (TDS 8). |
| `sqlServer.trustServerCertificate` | boolean |  | TrustServerCertificate: accept the certificate of the server without checking it (self-signed servers in labs). |
| `sslMode` | disable \| prefer \| require \| verify-ca \| verify-full |  | SSLMode (PostgreSQL only): disable, prefer (default), require, verify-ca or verify-full. |

### status

| Field | Type | Default | Description |
|---|---|---|---|
| `conditions` | []object |  |  |
| `conditions[].lastTransitionTime` | string (required) |  | lastTransitionTime is the last time the condition transitioned from one status to another. This should be when the underlying condition changed. If that is not known, then using the time when the API field changed is acceptable. |
| `conditions[].message` | string (required) |  | message is a human readable message indicating details about the transition. This may be an empty string. |
| `conditions[].observedGeneration` | integer |  | observedGeneration represents the .metadata.generation that the condition was set based upon. For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date with respect to the current state of the instance. |
| `conditions[].reason` | string (required) |  | reason contains a programmatic identifier indicating the reason for the condition's last transition. Producers of specific condition types may define expected values and meanings for this field, and whether the values are considered a guaranteed API. The value should be a CamelCase string. This field may not be empty. |
| `conditions[].status` | True \| False \| Unknown (required) |  | status of the condition, one of True, False, Unknown. |
| `conditions[].type` | string (required) |  | type of condition in CamelCase or in foo.example.com/CamelCase. |
| `lastCheckTime` | string |  |  |
| `observedGeneration` | integer |  |  |
| `secretName` | string |  | SecretName written for the backend. |

## DXWCMLibraryImport

DXWCMLibraryImport imports Web Content Manager libraries into HCL DX Compose (base or virtual portal) from a JCR export, once per source revision.

Short names: `dxwcmimport`

### spec

| Field | Type | Default | Description |
|---|---|---|---|
| `access` | []object |  | Access: roles granted on every imported library after the import. The access control of the source refers to users and groups that may not exist in the target. |
| `access[].dn` | string (required) |  | DN of the user or group, for example cn=dxadmins,ou=groups,dc=example,dc=com |
| `access[].role` | User \| Contributor \| Editor \| Manager \| Administrator (required) |  | Role in the library. |
| `access[].type` | group \| user | `group` | Type of the principal. |
| `connectionRef` | object (required) |  | ConnectionRef: the DXConnection of the DX that receives the libraries. |
| `connectionRef.name` | string (required) |  | Name of the object. |
| `dependsOn` | []object |  | DependsOn: resources that must be Ready first. |
| `dependsOn[].apiVersion` | string |  | APIVersion of the object, for example apps/v1 (default) or dx.europesip.com/v1alpha1. |
| `dependsOn[].kind` | Deployment \| StatefulSet \| Job \| DXScriptApplication \| DXPage \| DXDamCollection \| DXDatabase \| DXTheme \| DXWCMLibraryImport \| DXXMLAccess (required) |  | Kind: Deployment, StatefulSet, Job, DXScriptApplication, DXPage, DXDamCollection, DXDatabase, DXTheme, DXWCMLibraryImport or DXXMLAccess. |
| `dependsOn[].name` | string (required) |  | Name of the object, in the same namespace. |
| `dryRun` | boolean |  | DryRun: only read the export and the target and report what would be imported or skipped (status), without uploading or importing anything. |
| `libraries` | object |  | Libraries to import. Empty: every library of the export. |
| `libraries.exclude` | []string |  | Exclude: titles of the libraries to leave out (applied after include). |
| `libraries.excludeHCLDefaults` | boolean |  | ExcludeHCLDefaults leaves out the libraries that HCL DX ships (Web Content, Portal Site, Script Portlet Library, Web Content Templates 3.0, ...), so that only the own libraries of the export are imported. |
| `libraries.include` | []string |  | Include: titles of the libraries to import. When set, only these (each one must be in the export). |
| `mode` | Import \| ImportCopy | `Import` | Mode: Import keeps the IDs of the export (importing again updates the same items); ImportCopy gives new IDs. |
| `overwrite` | boolean |  | Overwrite: import also the libraries that already exist in the target (compared by title). Default false: they are skipped and listed in status.skippedLibraries. |
| `portalSiteLibraryOverwrite` | boolean |  | PortalSiteLibraryOverwrite: the Portal Site library (the managed pages of the portal, fixed ID TWFuYWdlZCBQYWdlcyBSb290IExpYnJhcnk) is never imported, even when it is in the export or in libraries.include and even with overwrite: true, unless this is true. Default false. |
| `source` | object (required) |  | Source of the export: a .tar.bz2, .tar.gz/.tgz or .zip archive (URL), an OCI image or a ConfigMap. It holds a WCM library export in JCR format (folder with <library>.node files), as written by ConfigEngine export-wcm-data (traditional DX) or by the WCM data module of DX Compose (taskType=export). |
| `source.configMap` | object |  | ConfigMap: every key of the ConfigMap is a file (data and binaryData). Handy for small applications: a ConfigMap and its Secret are limited to 1 MiB. Keys cannot contain "/", so a key "assets__app.js" becomes the file "assets/app.js". |
| `source.configMap.name` | string (required) |  | Name of the ConfigMap. |
| `source.image` | object |  | Image: an OCI image (a "bundle image") that carries the files. The operator reads its layers directly from the registry: nothing runs in the cluster. Use a digest (repo@sha256:...) for immutable deployments. |
| `source.image.path` | string | `/app` | Path inside the image where the files are (default /app). With the default and nothing under /app, the only top-level folder with files that is not part of an operating system is used (for example /export). |
| `source.image.pullSecrets` | []object |  | PullSecrets: Secrets of type kubernetes.io/dockerconfigjson for a private registry. |
| `source.image.pullSecrets[].name` | string (required) |  | Name of the object. |
| `source.image.ref` | string (required) |  | Reference of the image, for example ghcr.io/acme/my-app:1.2.0 or ghcr.io/acme/my-app@sha256:... |
| `source.url` | object |  | URL: a .tar.gz, .tgz or .zip archive downloaded over HTTP(S), for example a CI artifact or a GitHub release asset. |
| `source.url.path` | string |  | Path inside the archive where the files are (default: the root). |
| `source.url.sha256` | string |  | SHA256 of the archive (hex). Recommended: the download is rejected if it does not match, and the operator only downloads it again when this value changes. |
| `source.url.url` | string (required) |  | URL of a .tar.gz, .tgz or .zip archive. |
| `suspend` | boolean |  | Suspend stops the reconciliation. |
| `timeout` | string |  | Timeout of each import request (one per chunk). Default 2h. |
| `upload` | object |  | Upload settings. |
| `upload.maxChunkFiles` | integer |  | MaxChunkFiles: at most this many files per chunk (default 4000), so that each import request ends well before the proxies in front of DX cut it (the HAProxy of DX Compose: 20 minutes). DX imports ~60 files/s for new items and ~7 files/s when it updates existing ones (overwrite). 0 = no limit. |
| `upload.maxChunkSize` | int or string |  | MaxChunkSize: the libraries are packed into zips no bigger than this, uploaded and imported one after the other (DX dxFileTransfer accepts at most 500 MB per upload). Default 450Mi. |
| `virtualPortal` | object |  | VirtualPortal that receives the libraries. Empty: the base portal. |
| `virtualPortal.context` | string (required) |  | Context: URL context of the virtual portal (the part after /wps/portal/), for example "europesip". |
| `virtualPortal.create` | boolean |  | Create the virtual portal when it does not exist (XMLAccess, PortalVPHandler). Default false: a missing virtual portal makes the import fail before anything is downloaded or uploaded. |
| `virtualPortal.description` | string |  | Description of the virtual portal when the operator creates it. |
| `virtualPortal.realm` | string |  | Realm of the virtual portal when the operator creates it (default: the realm of the first virtual portal that already exists, else FederatedRealm and then defaultWIMFileBasedRealm, each checked in the list of virtual portals). |
| `virtualPortal.title` | string |  | Title of the virtual portal when the operator creates it (default: the context). |

### status

| Field | Type | Default | Description |
|---|---|---|---|
| `appliedHash` | string |  | AppliedHash of the spec and the source revision of the last finished run: the import runs again only when it changes. |
| `chunks` | integer |  | Chunks: number of zips the libraries were packed into. |
| `completionTime` | string |  |  |
| `conditions` | []object |  |  |
| `conditions[].lastTransitionTime` | string (required) |  | lastTransitionTime is the last time the condition transitioned from one status to another. This should be when the underlying condition changed. If that is not known, then using the time when the API field changed is acceptable. |
| `conditions[].message` | string (required) |  | message is a human readable message indicating details about the transition. This may be an empty string. |
| `conditions[].observedGeneration` | integer |  | observedGeneration represents the .metadata.generation that the condition was set based upon. For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date with respect to the current state of the instance. |
| `conditions[].reason` | string (required) |  | reason contains a programmatic identifier indicating the reason for the condition's last transition. Producers of specific condition types may define expected values and meanings for this field, and whether the values are considered a guaranteed API. The value should be a CamelCase string. This field may not be empty. |
| `conditions[].status` | True \| False \| Unknown (required) |  | status of the condition, one of True, False, Unknown. |
| `conditions[].type` | string (required) |  | type of condition in CamelCase or in foo.example.com/CamelCase. |
| `currentChunk` | integer |  | CurrentChunk being uploaded or imported (1-based). |
| `dryRun` | boolean |  | DryRun: true when the status describes a dry run. |
| `exportLibraries` | []object |  | ExportLibraries: every library of the export, with its description, size and what this run does with it (written by every run, dry run included). |
| `exportLibraries[].bytes` | integer |  | Bytes and Files: its size in the export, before compression. |
| `exportLibraries[].description` | string |  | Description of the library in the source portal (icm:description, at most 300 characters). |
| `exportLibraries[].existsInTarget` | boolean |  | ExistsInTarget: a library with this title is already in the target portal. |
| `exportLibraries[].files` | integer |  |  |
| `exportLibraries[].plan` | Import \| Skip \| CannotUpload \| NotSelected (required) |  | Plan: Import, Skip (Portal Site, or it exists and overwrite is false), CannotUpload (names DX rejects) or NotSelected (left out by include, exclude or excludeHCLDefaults). |
| `exportLibraries[].reason` | string |  | Reason of a plan other than Import. |
| `exportLibraries[].title` | string (required) |  |  |
| `failedLibraries` | []object |  |  |
| `failedLibraries[].reason` | string |  | Reason when it was skipped or failed. |
| `failedLibraries[].title` | string (required) |  |  |
| `importedLibraries` | []string |  |  |
| `librariesInExport` | integer |  | LibrariesInExport: number of libraries found in the export. |
| `message` | string |  | Message: last result in words. |
| `observedGeneration` | integer |  |  |
| `phase` | string |  | WCMImportPhase is the step an import is in. |
| `resume` | object |  | Resume: the plan and progress of a run with chunks, kept while it runs so that an operator that restarts goes on at the chunk it was on instead of starting again (0.9.1). Removed when the run ends. |
| `resume.attempt` | integer |  | Attempt: number of the run on this plan (1, 2 after a restart...); it names the dxFileTransfer folders, so a folder DX may still be reading is never deleted or reused. |
| `resume.chunkStartedAt` | string |  | ChunkStartedAt: when the import request of chunk Completed+1 was sent to DX (empty while it is packed or uploaded). Set when the operator stops: DX may still be importing that chunk. |
| `resume.chunks` | [][]string (required) |  | Chunks: the titles of the libraries of each chunk, in order. |
| `resume.completed` | integer (required) |  | Completed: chunks finished (imported, or failed and recorded in Failed). |
| `resume.existing` | []string |  | Existing: planned libraries that already existed in the target before the run (lowercase titles). |
| `resume.failed` | []object |  | Failed: the libraries of finished chunks that failed, with the reason. |
| `resume.failed[].reason` | string |  | Reason when it was skipped or failed. |
| `resume.failed[].title` | string (required) |  |  |
| `resume.hash` | string (required) |  | Hash of the spec the plan was made for (as appliedHash): another spec starts a new run. |
| `resume.longestChunkSeconds` | integer |  | LongestChunkSeconds: the longest import of a finished chunk of this run (to estimate how long DX may still be busy with an interrupted one). |
| `resume.sourceRevision` | string |  | SourceRevision the plan was made for: another revision of the export starts a new run. |
| `skippedLibraries` | []object |  |  |
| `skippedLibraries[].reason` | string |  | Reason when it was skipped or failed. |
| `skippedLibraries[].title` | string (required) |  |  |
| `sourceRevision` | string |  | SourceRevision of the export. |
| `startTime` | string |  |  |

## DXWCMLibraryExport

DXWCMLibraryExport exports Web Content Manager libraries of HCL DX Compose (base or virtual portal) to an OCI artifact (the zip of the export and EXPORT-INFO.txt), once per spec. DXWCMLibraryImport imports it elsewhere.

Short names: `dxwcmexport`

### spec

| Field | Type | Default | Description |
|---|---|---|---|
| `connectionRef` | object (required) |  | ConnectionRef: the DXConnection of the DX the libraries are exported from. |
| `connectionRef.name` | string (required) |  | Name of the object. |
| `dependsOn` | []object |  | DependsOn: resources that must be Ready first. |
| `dependsOn[].apiVersion` | string |  | APIVersion of the object, for example apps/v1 (default) or dx.europesip.com/v1alpha1. |
| `dependsOn[].kind` | Deployment \| StatefulSet \| Job \| DXScriptApplication \| DXPage \| DXDamCollection \| DXDatabase \| DXTheme \| DXWCMLibraryImport \| DXXMLAccess (required) |  | Kind: Deployment, StatefulSet, Job, DXScriptApplication, DXPage, DXDamCollection, DXDatabase, DXTheme, DXWCMLibraryImport or DXXMLAccess. |
| `dependsOn[].name` | string (required) |  | Name of the object, in the same namespace. |
| `destination` | object (required) |  | Destination of the export. |
| `destination.attributes` | object |  | Attributes: free key/value labels of the artifact, written as manifest annotations com.europesip.dx.attr.<key> next to the standard ones (docs/artifact-annotations.md), so artifacts can be listed and filtered by them later. Keys: lowercase letters, digits, dots and dashes (at most 63); values at most 256 characters. |
| `destination.authors` | string |  | Authors: who exports it (annotations org.opencontainers.image.authors and com.europesip.dx.requested-by). Default: the annotation dx.europesip.com/changed-by of the resource. |
| `destination.image` | string (required) |  | Image: reference of the artifact, for example harbor.example.com/project/wcm/my-library-20261119:1. It holds the zip of the export (wcm-export-<name>.zip) and EXPORT-INFO.txt, and DXWCMLibraryImport reads it as an image source. |
| `destination.pushSecrets` | []object |  | PushSecrets: Secrets of type kubernetes.io/dockerconfigjson with push rights on the repository. |
| `destination.pushSecrets[].name` | string (required) |  | Name of the object. |
| `destination.reason` | string |  | Reason: why it is exported (annotation com.europesip.dx.reason and EXPORT-INFO.txt). Default: the annotation dx.europesip.com/reason of the resource (Backstage writes it), then the attribute reason. |
| `libraries` | []string (required) |  | Libraries: titles of the libraries to export (each one must exist). |
| `suspend` | boolean |  | Suspend stops the reconciliation. |
| `timeout` | string |  | Timeout of the export request of each library. Default 1h. |
| `virtualPortal` | string |  | VirtualPortal: URL context of the virtual portal the libraries are in. Empty: the base portal. |

### status

| Field | Type | Default | Description |
|---|---|---|---|
| `appliedHash` | string |  | AppliedHash of the spec of the last finished run: the export runs again only when it changes (or with the reconcile annotation). |
| `completionTime` | string |  |  |
| `conditions` | []object |  |  |
| `conditions[].lastTransitionTime` | string (required) |  | lastTransitionTime is the last time the condition transitioned from one status to another. This should be when the underlying condition changed. If that is not known, then using the time when the API field changed is acceptable. |
| `conditions[].message` | string (required) |  | message is a human readable message indicating details about the transition. This may be an empty string. |
| `conditions[].observedGeneration` | integer |  | observedGeneration represents the .metadata.generation that the condition was set based upon. For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date with respect to the current state of the instance. |
| `conditions[].reason` | string (required) |  | reason contains a programmatic identifier indicating the reason for the condition's last transition. Producers of specific condition types may define expected values and meanings for this field, and whether the values are considered a guaranteed API. The value should be a CamelCase string. This field may not be empty. |
| `conditions[].status` | True \| False \| Unknown (required) |  | status of the condition, one of True, False, Unknown. |
| `conditions[].type` | string (required) |  | type of condition in CamelCase or in foo.example.com/CamelCase. |
| `currentLibrary` | integer |  | CurrentLibrary being exported (1-based), while it runs. |
| `digest` | string |  | Digest of the manifest of the artifact. |
| `exportedLibraries` | []object |  | ExportedLibraries: the libraries in the artifact, with their size. |
| `exportedLibraries[].bytes` | integer |  | Bytes and Files: its size in the export, before compression. |
| `exportedLibraries[].files` | integer |  |  |
| `exportedLibraries[].title` | string (required) |  |  |
| `image` | string |  | Image: the artifact pushed, as repository@digest. |
| `message` | string |  | Message: last result in words. |
| `observedGeneration` | integer |  |  |
| `phase` | string |  | WCMExportPhase is the step an export is in. |
| `startTime` | string |  |  |
| `totalBytes` | integer |  | TotalBytes: size of the zip of the export. |

## DXExport

DXExport exports pages, the Portal Site library and WCM libraries of HCL DX Compose (base or virtual portal) into one portable OCI artifact, a "DX bundle" (EXPORT-INFO.txt, bundle.json, xmlaccess/, wcm/), once per spec. Every file is in the native format of DX (XMLAccess, the JCR export of the WCM data module), so the bundle can be imported into another DX Compose (DXXMLAccess, DXWCMLibraryImport) or into a traditional DX on WebSphere (xmlaccess.sh, ConfigEngine import-wcm-data).

Short names: `dxexport`

### spec

| Field | Type | Default | Description |
|---|---|---|---|
| `connectionRef` | object (required) |  | ConnectionRef: the DXConnection of the DX to export from. |
| `connectionRef.name` | string (required) |  | Name of the object. |
| `dependsOn` | []object |  | DependsOn: resources that must be Ready first. |
| `dependsOn[].apiVersion` | string |  | APIVersion of the object, for example apps/v1 (default) or dx.europesip.com/v1alpha1. |
| `dependsOn[].kind` | Deployment \| StatefulSet \| Job \| DXScriptApplication \| DXPage \| DXDamCollection \| DXDatabase \| DXTheme \| DXWCMLibraryImport \| DXXMLAccess (required) |  | Kind: Deployment, StatefulSet, Job, DXScriptApplication, DXPage, DXDamCollection, DXDatabase, DXTheme, DXWCMLibraryImport or DXXMLAccess. |
| `dependsOn[].name` | string (required) |  | Name of the object, in the same namespace. |
| `destination` | object (required) |  | Destination: the OCI artifact (the "DX bundle"), its push secrets and attributes. |
| `destination.attributes` | object |  | Attributes: free key/value labels of the artifact, written as manifest annotations com.europesip.dx.attr.<key> next to the standard ones (docs/artifact-annotations.md), so artifacts can be listed and filtered by them later. Keys: lowercase letters, digits, dots and dashes (at most 63); values at most 256 characters. |
| `destination.authors` | string |  | Authors: who exports it (annotations org.opencontainers.image.authors and com.europesip.dx.requested-by). Default: the annotation dx.europesip.com/changed-by of the resource. |
| `destination.image` | string (required) |  | Image: reference of the artifact, for example harbor.example.com/project/wcm/my-library-20261119:1. It holds the zip of the export (wcm-export-<name>.zip) and EXPORT-INFO.txt, and DXWCMLibraryImport reads it as an image source. |
| `destination.pushSecrets` | []object |  | PushSecrets: Secrets of type kubernetes.io/dockerconfigjson with push rights on the repository. |
| `destination.pushSecrets[].name` | string (required) |  | Name of the object. |
| `destination.reason` | string |  | Reason: why it is exported (annotation com.europesip.dx.reason and EXPORT-INFO.txt). Default: the annotation dx.europesip.com/reason of the resource (Backstage writes it), then the attribute reason. |
| `parts` | object (required) |  | Parts of the bundle. |
| `parts.libraries` | []string |  | Libraries: titles of WCM libraries to export with the WCM data module (wcm/wcm-export-<name>.zip, with Portal Site when portalSite is set). |
| `parts.pages` | []object |  | Pages: XMLAccess export of these pages (layout, portlets, properties, access, friendly URLs, the WCM content mapping of managed pages), as one request importable into another portal (xmlaccess/01-pages.xml). |
| `parts.pages[].descendants` | boolean | `True` | Descendants: also every page under it (export-descendants). Default true. |
| `parts.pages[].uniqueName` | string (required) |  | UniqueName of the page in DX (for example my-site). |
| `parts.portalSite` | boolean |  | PortalSite: also export the Portal Site library (the content of the managed pages), with the WCM data module. Imported after the pages. |
| `parts.themes` | []string |  | Themes: unique names of themes to export: for each one its registration with its skins (XMLAccess, an update request: themes/theme-<name>.xml) and its WebDAV folder (themes/theme-<name>-webdav.zip). Imported first: the pages refer to their themes and skins. |
| `suspend` | boolean |  | Suspend stops the reconciliation. |
| `timeout` | string |  | Timeout of each export request to DX. Default 1h. |
| `virtualPortal` | string |  | VirtualPortal: URL context of a virtual portal; empty for the base portal. |

### status

| Field | Type | Default | Description |
|---|---|---|---|
| `appliedHash` | string |  | AppliedHash of the spec of the last finished run. |
| `completionTime` | string |  |  |
| `conditions` | []object |  |  |
| `conditions[].lastTransitionTime` | string (required) |  | lastTransitionTime is the last time the condition transitioned from one status to another. This should be when the underlying condition changed. If that is not known, then using the time when the API field changed is acceptable. |
| `conditions[].message` | string (required) |  | message is a human readable message indicating details about the transition. This may be an empty string. |
| `conditions[].observedGeneration` | integer |  | observedGeneration represents the .metadata.generation that the condition was set based upon. For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date with respect to the current state of the instance. |
| `conditions[].reason` | string (required) |  | reason contains a programmatic identifier indicating the reason for the condition's last transition. Producers of specific condition types may define expected values and meanings for this field, and whether the values are considered a guaranteed API. The value should be a CamelCase string. This field may not be empty. |
| `conditions[].status` | True \| False \| Unknown (required) |  | status of the condition, one of True, False, Unknown. |
| `conditions[].type` | string (required) |  | type of condition in CamelCase or in foo.example.com/CamelCase. |
| `currentStep` | string |  | CurrentStep while it runs, in words. |
| `digest` | string |  |  |
| `exportedLibraries` | []object |  | ExportedLibraries: the WCM libraries in the bundle (Portal Site included), with their size. |
| `exportedLibraries[].bytes` | integer |  | Bytes and Files: its size in the export, before compression. |
| `exportedLibraries[].files` | integer |  |  |
| `exportedLibraries[].title` | string (required) |  |  |
| `files` | []object |  | Files of the bundle with their size and sha256. |
| `files[].bytes` | integer |  |  |
| `files[].path` | string (required) |  |  |
| `files[].sha256` | string |  |  |
| `image` | string |  | Image: the artifact pushed, as repository@digest. |
| `message` | string |  |  |
| `observedGeneration` | integer |  |  |
| `pages` | []object |  | Pages exported, with the content nodes of each. |
| `pages[].nodes` | integer |  | Nodes: content nodes exported for it (the page and, with descendants, the pages under it). |
| `pages[].uniqueName` | string (required) |  |  |
| `pagesExported` | integer |  | PagesExported: content nodes in xmlaccess/01-pages.xml. |
| `phase` | string |  | Phase: Pending, Exporting, Downloading, Pushing, Succeeded or Failed. |
| `startTime` | string |  |  |
| `themes` | []object |  | Themes exported: unique name, WebDAV folder, skins and number of files. |
| `themes[].files` | integer |  | Files of the WebDAV folder. |
| `themes[].folder` | string |  | Folder of the theme in the WebDAV store fs-type1/themes (empty: no static files there). |
| `themes[].skins` | []string |  |  |
| `themes[].uniqueName` | string (required) |  |  |
| `totalBytes` | integer |  | TotalBytes: size of all the files of the bundle. |
| `warnings` | []string |  | Warnings: what the target must already have (themes, skins, portlets) or may not import (see EXPORT-INFO.txt). |

## DXXMLAccess

DXXMLAccess runs XMLAccess requests against HCL DX (base or virtual portal), once per change of the spec or of its source, like a Job: it does not watch for drift.

Short names: `dxxml`

### spec

| Field | Type | Default | Description |
|---|---|---|---|
| `cleanup` | object |  | Cleanup: a request run when the resource is deleted. Without it, deleting the resource changes nothing in DX. A failed cleanup is reported as an event; the resource is removed anyway. |
| `cleanup.file` | string |  | File of spec.source with the request. |
| `cleanup.xml` | string |  | XML of the request (inline). |
| `connectionRef` | object (required) |  | ConnectionRef: the DXConnection of the DX (its user must be a DX administrator). |
| `connectionRef.name` | string (required) |  | Name of the object. |
| `continueOnError` | boolean |  | ContinueOnError: run the next requests after a failed one. Default false: stop at the first failure. |
| `dependsOn` | []object |  | DependsOn: resources that must be Ready first. |
| `dependsOn[].apiVersion` | string |  | APIVersion of the object, for example apps/v1 (default) or dx.europesip.com/v1alpha1. |
| `dependsOn[].kind` | Deployment \| StatefulSet \| Job \| DXScriptApplication \| DXPage \| DXDamCollection \| DXDatabase \| DXTheme \| DXWCMLibraryImport \| DXXMLAccess (required) |  | Kind: Deployment, StatefulSet, Job, DXScriptApplication, DXPage, DXDamCollection, DXDatabase, DXTheme, DXWCMLibraryImport or DXXMLAccess. |
| `dependsOn[].name` | string (required) |  | Name of the object, in the same namespace. |
| `dryRun` | boolean |  | DryRun: only fetch the files, check that each one is an XMLAccess request and report them, without calling DX. |
| `files` | []string |  | Files of the source to run, in this order. Empty: every *.xml file of the source, sorted by path. |
| `objectIDs` | Keep \| New | `Keep` | ObjectIDs: what DX does with the object IDs (objectid) of the resources the requests create, chosen when importing (as DXWCMLibraryImport mode Import / ImportCopy). Keep (default): the requests are sent as they are, so the IDs of the XML are kept (staging → production, portals that are syndicated later; pair it with mode Import for Portal Site). New: create-oids="true" is set on every <request>, so DX gives new IDs (a copy into a portal where they would collide; pair it with mode ImportCopy). Also for XML exported with xmlaccess.sh of a traditional DX. |
| `output` | object |  | Output: keep DX's answer to every request in a ConfigMap (handy for export requests). |
| `output.configMap` | object |  | ConfigMap that receives one key per request: <file name> ("/" becomes "__"; "request.xml" for spec.xml) with DX's answer. The operator creates it and owns it (deleted with the resource). A ConfigMap holds at most 1 MiB, so answers bigger than 900 KiB are never cut: the ConfigMap only gets a README key, and without oci the run fails with OutputTooLarge. Use oci for exports. |
| `output.configMap.name` | string (required) |  | Name of the object. |
| `output.oci` | object |  | OCI: push the answers to a registry (for example Harbor) as an OCI artifact, one file per request plus results.json, the way "oras push" does: versioned, with no size limit, readable with "oras pull" or as the source of another resource (for example a DXXMLAccess of another environment). Every run pushes a new tag. |
| `output.oci.pushSecrets` | []object |  | PushSecrets: Secrets of type kubernetes.io/dockerconfigjson with credentials that may push to the repository. |
| `output.oci.pushSecrets[].name` | string (required) |  | Name of the object. |
| `output.oci.repository` | string (required) |  | Repository without tag, for example harbor.example.com/dx-exports/url-mappings. |
| `output.oci.tag` | string |  | Tag of each run. ${DATE} is replaced by the time of the run (yyyymmdd-hhmmss, UTC). Default: ${DATE}. |
| `source` | object |  | Source of the files with the requests: an OCI image or ORAS artifact (Harbor), an archive URL (for example the archive of a folder of a Git repository: https://gitlab.example.com/g/p/-/archive/main/p-main.tar.gz with path p-main/xmlaccess, or an S3 presigned URL) or a ConfigMap. |
| `source.configMap` | object |  | ConfigMap: every key of the ConfigMap is a file (data and binaryData). Handy for small applications: a ConfigMap and its Secret are limited to 1 MiB. Keys cannot contain "/", so a key "assets__app.js" becomes the file "assets/app.js". |
| `source.configMap.name` | string (required) |  | Name of the ConfigMap. |
| `source.image` | object |  | Image: an OCI image (a "bundle image") that carries the files. The operator reads its layers directly from the registry: nothing runs in the cluster. Use a digest (repo@sha256:...) for immutable deployments. |
| `source.image.path` | string | `/app` | Path inside the image where the files are (default /app). With the default and nothing under /app, the only top-level folder with files that is not part of an operating system is used (for example /export). |
| `source.image.pullSecrets` | []object |  | PullSecrets: Secrets of type kubernetes.io/dockerconfigjson for a private registry. |
| `source.image.pullSecrets[].name` | string (required) |  | Name of the object. |
| `source.image.ref` | string (required) |  | Reference of the image, for example ghcr.io/acme/my-app:1.2.0 or ghcr.io/acme/my-app@sha256:... |
| `source.url` | object |  | URL: a .tar.gz, .tgz or .zip archive downloaded over HTTP(S), for example a CI artifact or a GitHub release asset. |
| `source.url.path` | string |  | Path inside the archive where the files are (default: the root). |
| `source.url.sha256` | string |  | SHA256 of the archive (hex). Recommended: the download is rejected if it does not match, and the operator only downloads it again when this value changes. |
| `source.url.url` | string (required) |  | URL of a .tar.gz, .tgz or .zip archive. |
| `suspend` | boolean |  | Suspend stops the reconciliation. |
| `timeout` | string |  | Timeout of each request. Default 10m. |
| `variables` | object |  | Variables: ${NAME} in the XML is replaced by the value (not for secrets: the spec is plain text). |
| `virtualPortal` | object |  | VirtualPortal: send the requests to this virtual portal. Empty: the base portal. |
| `virtualPortal.context` | string (required) |  | Context: URL context of the virtual portal (the part after /wps/portal/), for example "europesip", or "host:<host name>" for a virtual portal mapped to a host name (the requests go to the base URL with that Host). |
| `xml` | string |  | XML: one request, inline. |

### status

| Field | Type | Default | Description |
|---|---|---|---|
| `appliedHash` | string |  | AppliedHash of the spec, the source revision and the reconcile annotation of the last finished run: it runs again only when it changes. |
| `completionTime` | string |  |  |
| `conditions` | []object |  |  |
| `conditions[].lastTransitionTime` | string (required) |  | lastTransitionTime is the last time the condition transitioned from one status to another. This should be when the underlying condition changed. If that is not known, then using the time when the API field changed is acceptable. |
| `conditions[].message` | string (required) |  | message is a human readable message indicating details about the transition. This may be an empty string. |
| `conditions[].observedGeneration` | integer |  | observedGeneration represents the .metadata.generation that the condition was set based upon. For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date with respect to the current state of the instance. |
| `conditions[].reason` | string (required) |  | reason contains a programmatic identifier indicating the reason for the condition's last transition. Producers of specific condition types may define expected values and meanings for this field, and whether the values are considered a guaranteed API. The value should be a CamelCase string. This field may not be empty. |
| `conditions[].status` | True \| False \| Unknown (required) |  | status of the condition, one of True, False, Unknown. |
| `conditions[].type` | string (required) |  | type of condition in CamelCase or in foo.example.com/CamelCase. |
| `dryRun` | boolean |  | DryRun: true when the status describes a dry run. |
| `message` | string |  | Message: last result in words. |
| `observedGeneration` | integer |  |  |
| `outputDigest` | string |  | OutputDigest: repository@sha256:... of that artifact (immutable). |
| `outputRef` | string |  | OutputRef: the artifact pushed by the last run (repository:tag), with output.oci. |
| `phase` | string |  | XMLAccessPhase is the step a run is in. |
| `results` | []object |  | Results: one entry per request, in the order they ran. |
| `results[].file` | string (required) |  | File of the source, or "request.xml" for spec.xml. |
| `results[].message` | string |  | Message: the first message of DX when it failed. |
| `results[].result` | string (required) |  | Result: ok, error, skipped (after an earlier failure) or checked (dry run). |
| `results[].type` | string |  | Type of the request (update, export...). |
| `sourceRevision` | string |  | SourceRevision of the files. |
| `startTime` | string |  |  |

## DXWCMAdminTask

DXWCMAdminTask runs a maintenance module of Web Content Manager on DX Compose (member fixer, workflow checker), the ConfigEngine run-wcm-admin-task-* of traditional DX, once per spec; report only unless spec.fix.

Short names: `dxwcmadmin`

### spec

| Field | Type | Default | Description |
|---|---|---|---|
| `allLibraries` | boolean |  | AllLibraries: every library of the portal (read from WCM REST when the run starts), one request per library. |
| `connectionRef` | object (required) |  | ConnectionRef: the DXConnection of the DX. |
| `connectionRef.name` | string (required) |  | Name of the object. |
| `dependsOn` | []object |  | DependsOn: resources that must be Ready first. |
| `dependsOn[].apiVersion` | string |  | APIVersion of the object, for example apps/v1 (default) or dx.europesip.com/v1alpha1. |
| `dependsOn[].kind` | Deployment \| StatefulSet \| Job \| DXScriptApplication \| DXPage \| DXDamCollection \| DXDatabase \| DXTheme \| DXWCMLibraryImport \| DXXMLAccess (required) |  | Kind: Deployment, StatefulSet, Job, DXScriptApplication, DXPage, DXDamCollection, DXDatabase, DXTheme, DXWCMLibraryImport or DXXMLAccess. |
| `dependsOn[].name` | string (required) |  | Name of the object, in the same namespace. |
| `fix` | boolean |  | Fix: apply the changes. Default false: report only (DX changes nothing). Run a report first: HCL warns that the fixes may not be easy to undo. |
| `libraries` | []string |  | Libraries to process, by title. One request per library, one after the other. |
| `memberFixer` | object |  | MemberFixer options (task MemberFixer). |
| `memberFixer.altDn` | update \| remove |  | AltDn: references to users or groups that no longer exist: update replaces them with the alternate DNs of MemberFixerModule.properties, remove deletes them (altDn). |
| `memberFixer.invalidDn` | update \| remove |  | InvalidDn: references with an invalid DN: update replaces them with the DN of the portal administrator, remove deletes them (invalidDn). |
| `memberFixer.mismatchedId` | update \| remove |  | MismatchedId: references to users whose unique ID changed in the user repository: update fixes the ID, remove deletes them (mismatchedId). HCL warns to use it with care, mainly together with invalidDn. |
| `memberFixer.noRealmDn` | boolean |  | NoRealmDn: also check references outside the base DNs of every realm (noRealmDn). |
| `memberFixer.realm` | string |  | Realm to process in a federated user registry (default: the default realm). |
| `output` | object |  | Output: where else the report goes. |
| `output.oci` | object |  | OCI: push the report of every library as an OCI artifact (one file per library and REPORT-INFO.txt). |
| `output.oci.pushSecrets` | []object |  | PushSecrets: Secrets of type kubernetes.io/dockerconfigjson with credentials that may push to the repository. |
| `output.oci.pushSecrets[].name` | string (required) |  | Name of the object. |
| `output.oci.repository` | string (required) |  | Repository without tag, for example harbor.example.com/dx-exports/url-mappings. |
| `output.oci.tag` | string |  | Tag of each run. ${DATE} is replaced by the time of the run (yyyymmdd-hhmmss, UTC). Default: ${DATE}. |
| `preserveDates` | boolean |  | PreserveDates: keep the last modified date of the items that are saved (preserve_dates). |
| `restrictOn` | []Content \| Folder \| Project \| PresentationTemplate \| AuthoringTemplate \| ContentTemplate \| SiteAreaTemplate \| Taxonomy \| Category \| SiteArea \| Workflow \| WorkflowStage \| WorkflowAction \| Cmpnt |  | RestrictOn: only these item types (default: all). |
| `suspend` | boolean |  | Suspend stops the reconciliation. |
| `task` | MemberFixer \| WorkflowControlChecker (required) |  | Task: the module to run. |
| `timeout` | string |  | Timeout of the request of each library. Default 1h. |
| `virtualPortal` | string |  | VirtualPortal: URL context of a virtual portal; empty for the base portal. |
| `workflowChecker` | object |  | WorkflowChecker options (task WorkflowControlChecker). |
| `workflowChecker.preserveSecurityInheritancePropagation` | boolean |  | PreserveSecurityInheritancePropagation, with updateDocSecurity: keep the inheritance and propagation of the security of each item. |
| `workflowChecker.repairInvalidWorkflow` | boolean |  | RepairInvalidWorkflow finds the items whose workflow and workflow stage are both empty; with fix it moves them to the internal system workflow. |
| `workflowChecker.rescheduleActions` | boolean |  | RescheduleActions schedules again the pending workflow actions (scheduled moves, expiry...). |
| `workflowChecker.updateDocSecurity` | boolean |  | UpdateDocSecurity saves every workflowed item again, applying the security of its workflow stage. |

### status

| Field | Type | Default | Description |
|---|---|---|---|
| `appliedHash` | string |  | AppliedHash of the spec of the last finished run (it runs again only when the spec changes, or with the annotation dx.europesip.com/reconcile). |
| `completionTime` | string |  |  |
| `conditions` | []object |  |  |
| `conditions[].lastTransitionTime` | string (required) |  | lastTransitionTime is the last time the condition transitioned from one status to another. This should be when the underlying condition changed. If that is not known, then using the time when the API field changed is acceptable. |
| `conditions[].message` | string (required) |  | message is a human readable message indicating details about the transition. This may be an empty string. |
| `conditions[].observedGeneration` | integer |  | observedGeneration represents the .metadata.generation that the condition was set based upon. For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date with respect to the current state of the instance. |
| `conditions[].reason` | string (required) |  | reason contains a programmatic identifier indicating the reason for the condition's last transition. Producers of specific condition types may define expected values and meanings for this field, and whether the values are considered a guaranteed API. The value should be a CamelCase string. This field may not be empty. |
| `conditions[].status` | True \| False \| Unknown (required) |  | status of the condition, one of True, False, Unknown. |
| `conditions[].type` | string (required) |  | type of condition in CamelCase or in foo.example.com/CamelCase. |
| `currentLibrary` | integer |  | CurrentLibrary being processed (1-based), while it runs. |
| `libraries` | []object |  | Libraries: the summary of each library, in order. |
| `libraries[].errors` | integer |  | Errors DX detected. |
| `libraries[].itemsProcessed` | integer |  | ItemsProcessed, ItemsUpdated: "Items Processed", "Items Updated and Saved". |
| `libraries[].itemsUpdated` | integer |  |  |
| `libraries[].library` | string (required) |  |  |
| `libraries[].referencesToRemove` | integer |  | Member fixer: references that need removal / update, virtual members that need update. |
| `libraries[].referencesToUpdate` | integer |  |  |
| `libraries[].result` | string (required) |  | Result: ok, or the error of the request. |
| `libraries[].virtualMembersToUpdate` | integer |  |  |
| `message` | string |  |  |
| `observedGeneration` | integer |  |  |
| `outputDigest` | string |  |  |
| `outputRef` | string |  | OutputRef and OutputDigest: the artifact with the report, when spec.output.oci is set. |
| `phase` | Pending \| Running \| Succeeded \| Failed |  | WCMAdminTaskPhase is where a run is. |
| `reportConfigMap` | string |  | ReportConfigMap: the ConfigMap with DX's answer for every library (the per item detail is only in the log of the Web Engine). |
| `startTime` | string |  |  |

## DXJavaExtension

DXJavaExtension is a Java extension (a portlet WAR or shared-library JARs) loaded from a registry onto the official DX Compose Web Engine image: no custom image (issue #54).

Short names: `dxjx`, `dxjavaext`

### spec

| Field | Type | Default | Description |
|---|---|---|---|
| `artifact` | object (required) |  | Artifact: the OCI artifact with the WAR or the JARs. |
| `artifact.pullSecrets` | []object |  | PullSecrets: Secrets of type kubernetes.io/dockerconfigjson in this namespace for a private registry (read-only access is enough). The init container of the Web Engine uses them too. |
| `artifact.pullSecrets[].name` | string (required) |  | Name of the object. |
| `artifact.ref` | string (required) |  | Ref of the artifact, for example harbor.example.com/dx-artifacts/java-extensions/portlets/my-portlet:1.0.0 or ...@sha256:... The artifact has one file: a WAR (or a tar/tar.gz of the expanded WAR) for a portlet, a JAR (or a tar/tar.gz of JARs) for a shared library. A tag is resolved to its digest before any rollout, and the Web Engine always loads that digest. |
| `connectionRef` | object (required) |  | ConnectionRef: the DXConnection of the portal (used to register the portlets with XMLAccess). |
| `connectionRef.name` | string (required) |  | Name of the object. |
| `contextRoot` | string |  | ContextRoot of the web application (portlets; default /<metadata.name>). Must start with a slash. |
| `delivery` | webhook \| startupHook | `webhook` | Delivery: how the files reach the Web Engine (issue #72). webhook (default): the operator's admission webhook adds an init container to the Web Engine pod (namespace label dx.europesip.com/java-extensions=enabled). startupHook: a script that the operator writes on a volume mounted on the HCL customer startup folder (chart value volumes.webEngine.customPVCs, mountPath /opt/openliberty/wlp/usr/svrcfg/bin/customer/startup) downloads them through the operator on every container start; no webhook, and the namespace must NOT have the webhook label. All the extensions of one Web Engine must use the same mode. |
| `fileName` | string |  | FileName of the WAR in customApplications (default <metadata.name>.war) or of the JAR in customSharedLib (default <metadata.name>.jar). |
| `identifiers` | object |  | Identifiers: the same identifiers in every environment (portlet unique names; issue #69). |
| `identifiers.uniqueNames` | boolean | `True` | UniqueNames: register every portlet with the unique name <portlet-app uid>.<portlet-name>, derived from portlet.xml (default true). Registrations made before get it on the next reconcile. |
| `optional` | boolean |  | Optional: when the artifact cannot be pulled while a Web Engine pod starts, start without it (a warning in the init container log) instead of failing the pod. |
| `page` | object |  | Page: optional page where the first portlet is placed. |
| `page.anonymous` | boolean | `True` | Anonymous: anonymous users can see the page and the portlet (default true). |
| `page.friendlyName` | string |  | FriendlyName: the URL segment of the page (…/wps/portal/<parent>/<friendlyName>). |
| `page.parentUniqueName` | string | `ibm.portal.Home` | ParentUniqueName: the parent page (default ibm.portal.Home, the Home label). |
| `page.title` | string (required) |  | Title of the page (every locale in titles takes precedence). |
| `page.titles` | object |  | Titles per locale, for example {"es": "Escaparate"}. |
| `page.uniqueName` | string (required) |  | UniqueName of the page. |
| `portletAppUID` | string |  | PortletAppUID: uid of the portlet application in DX (default: the id attribute of <portlet-app> in portlet.xml, or the annotation com.europesip.dx.java.webapp-uid of the artifact without ".webmod"). |
| `register` | boolean | `True` | Register the portlets in DX with XMLAccess predeployed (default true; portlets only). Only done when they are not registered yet or when the portlets of portlet.xml change. |
| `rolloutTimeout` | string |  | RolloutTimeout: how long a rollout may take before the operator goes back to the previous digest (default 30m). |
| `target` | object |  | Target: the Web Engine (defaults of the HCL chart: StatefulSet dx-deployment-web-engine, container web-engine). |
| `target.container` | string | `web-engine` | Container of the Web Engine in that StatefulSet. |
| `target.statefulSet` | string | `dx-deployment-web-engine` | StatefulSet of the Web Engine in this namespace (the HCL chart names it <release>-web-engine). |
| `type` | portlet \| sharedLibrary | `portlet` | Type: portlet (a WAR with portlet.xml: loaded by Liberty and registered in DX) or sharedLibrary (JARs on the global classpath of the Web Engine, libraries/customSharedLib). |

### status

| Field | Type | Default | Description |
|---|---|---|---|
| `conditions` | []object |  | Conditions: Ready, ArtifactResolved, RolledOut, Registered. |
| `conditions[].lastTransitionTime` | string (required) |  | lastTransitionTime is the last time the condition transitioned from one status to another. This should be when the underlying condition changed. If that is not known, then using the time when the API field changed is acceptable. |
| `conditions[].message` | string (required) |  | message is a human readable message indicating details about the transition. This may be an empty string. |
| `conditions[].observedGeneration` | integer |  | observedGeneration represents the .metadata.generation that the condition was set based upon. For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date with respect to the current state of the instance. |
| `conditions[].reason` | string (required) |  | reason contains a programmatic identifier indicating the reason for the condition's last transition. Producers of specific condition types may define expected values and meanings for this field, and whether the values are considered a guaranteed API. The value should be a CamelCase string. This field may not be empty. |
| `conditions[].status` | True \| False \| Unknown (required) |  | status of the condition, one of True, False, Unknown. |
| `conditions[].type` | string (required) |  | type of condition in CamelCase or in foo.example.com/CamelCase. |
| `desiredRef` | string |  | DesiredRef: repository@digest that the Web Engine pods must load (the webhook injects this one). |
| `failedRef` | string |  | FailedRef: repository@digest whose rollout failed and was rolled back; it is not rolled out again until the spec changes. |
| `observedGeneration` | integer |  | ObservedGeneration: the generation of the spec that the status describes. |
| `portletAppObjectID` | string |  | PortletAppObjectID: object ID of the portlet application in DX. |
| `portletAppUID` | string |  | PortletAppUID registered in DX. |
| `portletIDs` | []object |  | PortletIDs: unique name (the same in every environment) and object ID (generated by DX, different in each environment) of every registered portlet. |
| `portletIDs[].name` | string (required) |  | Name: the <portlet-name> in portlet.xml. |
| `portletIDs[].objectID` | string |  | ObjectID in DX. |
| `portletIDs[].uniqueName` | string |  | UniqueName in DX. |
| `portlets` | []string |  | Portlets registered in DX (names from portlet.xml). |
| `previousRef` | string |  | PreviousRef: repository@digest before the last change (the rollback target). |
| `registeredHash` | string |  | RegisteredHash: hash of what was registered (uid, portlets, context root, page); registration runs again only when it changes. |
| `resolvedDigest` | string |  | ResolvedDigest: the digest of artifact.ref the last time it was resolved. |
| `rolledOutRef` | string |  | RolledOutRef: repository@digest every Web Engine pod runs with after the last finished rollout. |
| `rolloutStarted` | string |  | RolloutStarted: when the current rollout started. |
| `startupHookClaim` | string |  | StartupHookClaim: the PVC mounted on the HCL customer startup folder (delivery startupHook). |
| `webModuleObjectID` | string |  | WebModuleObjectID: object ID of the web module in DX. |

