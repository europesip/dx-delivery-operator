# DX Delivery Operator

[![CI](https://github.com/europesip/dx-delivery-operator/actions/workflows/ci.yml/badge.svg)](https://github.com/europesip/dx-delivery-operator/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/europesip/dx-delivery-operator)](CHANGELOG.md)
[![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue)](LICENSE)
[![Artifact Hub](https://img.shields.io/endpoint?url=https://artifacthub.io/badge/repository/dx-delivery-operator)](https://artifacthub.io/packages/helm/dx-delivery-operator/dx-delivery-operator)
[![OperatorHub.io](https://img.shields.io/badge/OperatorHub.io-dx--delivery--operator-blue)](https://operatorhub.io/operator/dx-delivery-operator)

[Español](README.es.md) · [Documentation](docs/index.md) · [Release history](CHANGELOG.md) · [Roadmap](https://github.com/orgs/europesip/projects/3)

**Deliver HCL DX applications and content from Git, the Kubernetes way.** Declare a Script Application, its pages,
its DAM files, its database, a theme or a Java portlet in YAML; the operator puts them in DX, reports their state in
Kubernetes and puts them back when someone changes or deletes them in DX. It also moves WCM libraries, pages and whole
portal bundles between portals as OCI artifacts.

| | |
|---|---|
| **For** | Teams that run HCL DX Compose (or DX Core) on Kubernetes and deliver their own applications and content |
| **The problem** | DXClient pushes are one-off, imperative steps: nothing in Kubernetes knows what is in DX, every change is a full re-run, pages, DAM and databases need scripts, and changes made by hand in DX go unnoticed |
| **What it does** | Turns each piece into a **resource with a desired state and a status**, reconciled continuously against DX |
| **Value** | GitOps for DX (Argo CD shows health), the same build in every environment, drift detection and restore, safe deletes, content moved between portals in a standard format |

It is not an HCL product. Tested on HCL DX Compose CF239 on k3s (Kubernetes 1.35).

![kubectl showing the applications, pages and theme of an intranet, all in sync](docs/images/kubectl-get.png)

## How it fits

```mermaid
flowchart LR
  git["Git / Argo CD<br/>YAML resources"] --> k8s
  subgraph k8s["Kubernetes"]
    res["DXScriptApplication · DXPage · DXDamCollection<br/>DXTheme · DXDatabase · DXJavaExtension<br/>DXWCMLibraryImport/Export · DXExport · DXXMLAccess"]
    op["DX Delivery Operator<br/>controllers · DXClient · admission webhook"]
    res -- "desired state" --> op
    op -- "status · events" --> res
  end
  reg[("OCI registry<br/>app images · artifacts")]
  db[("PostgreSQL · Oracle<br/>SQL Server")]
  subgraph dx["HCL DX"]
    wcm["WCM · pages (XMLAccess)<br/>DAM · themes (WebDAV)"]
    we["Web Engine pod<br/>(official image)"]
  end
  reg -- "sources, exports, Java extensions" --- op
  op -- "push · check · restore" --> wcm
  op -- "init container" --> we
  op -- "database + Secret" --> db
```

## Features

| Area | Resources | What you get |
|---|---|---|
| **Deliver applications** | `DXScriptApplication`, `DXPage`, `DXDamCollection`, `DXTheme`, `DXDatabase` | A Script Application from an OCI image, a ConfigMap or a URL, with per-environment `substitutions`; its pages, DAM files (stable URLs), theme and backend database. Pushed only when something changed; restored when deleted or edited in DX |
| **Move content between portals** | `DXWCMLibraryExport`, `DXWCMLibraryImport`, `DXExport`, `DXXMLAccess` | WCM libraries, the Portal Site, pages and XMLAccess as OCI artifacts in your registry, with a dry run first, automatic chunks, virtual portals; to and from DX Compose, DX Core and traditional DX on WebSphere |
| **Custom Java on DX Compose** | `DXJavaExtension` | JSR 168/286 portlets and shared-library JARs loaded onto the **official** Web Engine image (no custom image), rolled out one pod at a time with rollback, portlets registered automatically. Running custom Java on DX Compose requires the customer's entitlement to HCL's **Java Transition Module** (JTM) |
| **Maintain WCM** | `DXWCMAdminTask` | The member fixer and the workflow checker, in report mode unless you ask to fix |
| **Every resource** | | `dependsOn` (backend first), drift policy (`Restore` / `Report`), deletion policy (`Retain` / `Delete`), `suspend`, conditions, Kubernetes events, Argo CD health checks |

Every resource, in detail: [Features](docs/features.md) · every field: [API reference](docs/reference.md).

## Quick start

A first success in about 10 minutes, with [sample 01](samples/01-hello/hello.yaml) (one HTML file in a
ConfigMap and a page: no registry, no image build, no database). The full walk-through, with the OLM install and
what to do when a step fails: [Getting started](docs/getting-started.md).

Requirements: HCL DX Compose (tested on CF239) reachable over HTTPS from the cluster, a DX administrator user,
Kubernetes 1.27 or later (tested on 1.35), Helm 3.8 or later. **No registry login**: the chart and the images are
public.

1. **Install.** The operator image includes HCL DXClient, HCL software under its own licence
   ([LICENSE-DXClient.md](LICENSE-DXClient.md)): read it (`docker run --rm hclcr.io/dx-public/dxclient:v95_CF239_20261103-1404 /dxclient/bin/dxclient accept-license`) and accept it.
   With OLM (OperatorHub.io, OpenShift) the licence is accepted in the Subscription instead
   ([below](#install-from-a-catalog-operatorhubio-or-artifact-hub)).

   ```bash
   helm upgrade --install dxop oci://ghcr.io/europesip/charts/dx-delivery-operator --version 0.17.1 \
     -n dxop-system --create-namespace --set dxclient.acceptLicense=true
   ```

2. **Connect to DX.** Create the namespace and the Secret with the DX user, then apply
   [samples/00-connection.yaml](samples/00-connection.yaml) with `url` set to your DX host
   (`https://dx.example.com`: scheme and host only). Only for a self-signed or private certificate, also create a
   Secret `dx-ca` with the key `ca.crt` and uncomment `tlsCASecret` in that file.

   ```bash
   kubectl create namespace dxop-samples
   kubectl -n dxop-samples create secret generic dx-admin --from-literal=username='<DX admin>' --from-literal=password='<password>'
   curl -sLO https://raw.githubusercontent.com/europesip/dx-delivery-operator/main/samples/00-connection.yaml
   # edit url, then:
   kubectl -n dxop-samples apply -f 00-connection.yaml
   kubectl -n dxop-samples get dxconnection dx -o wide       # READY True: "signed in to https://dx.example.com as ..."
   ```

3. **Deliver the hello application and its page:**

   ```bash
   kubectl -n dxop-samples apply -f https://raw.githubusercontent.com/europesip/dx-delivery-operator/main/samples/01-hello/hello.yaml
   kubectl -n dxop-samples get dxscriptapplications,dxpages
   ```

   After about a minute both are `READY True` with reason `Created`; `kubectl -n dxop-samples get dxpage dxop-hello
   -o wide` shows the URL of the page in DX.

4. **If something is not Ready**, the reason and message say why:

   ```bash
   kubectl -n dxop-samples describe dxscriptapplication dxop-hello
   kubectl -n dxop-samples get events --sort-by=.lastTimestamp
   kubectl -n dxop-system logs deploy/dxop-dx-delivery-operator
   ```

   Every reason and its fix: [Troubleshooting](docs/troubleshooting.md).

A real application usually comes from an image of your own registry, calls a backend and waits for it
(`dependsOn`): see the illustrative [real-world example](docs/getting-started.md#a-real-world-example-illustrative)
and samples [02](samples/02-image/hello-dx.yaml) and [04](samples/04-backend-db/visits.yaml).

Values of the chart: [values.yaml](charts/dx-delivery-operator/values.yaml) (for example `watchNamespaces`).
Step-by-step guides: [Migrate a portal](docs/migration-guide.md) · [Java extensions](docs/java-extensions.md) ·
[DX Core](docs/dx-core.md).

## Install from a catalog: OperatorHub.io or Artifact Hub

The same operator is published in two public catalogs. Use the one that fits how you run your cluster; the Helm
command of the quick start keeps working as well.

| | [OperatorHub.io](https://operatorhub.io/operator/dx-delivery-operator) (OLM) | [Artifact Hub](https://artifacthub.io/packages/helm/dx-delivery-operator/dx-delivery-operator) (Helm chart) |
|---|---|---|
| **What you install** | The OLM bundle, through a `Subscription` | The Helm chart `oci://ghcr.io/europesip/charts/dx-delivery-operator` |
| **Upgrades** | **Automatic** from channel `alpha` (or with manual approval: `installPlanApproval: Manual`) | You choose when: `helm upgrade --version …`; Artifact Hub can e-mail you when a new version is out |
| **CRDs and RBAC** | Installed and upgraded by OLM | Installed by the chart |
| **Best for** | Clusters that already use OLM, and OpenShift (where OperatorHub is built into the console) | Helm and Argo CD users; teams that want to read the values, the CRDs and the images before installing |
| **Extra** | One standard way to install and update all your operators | Verified publisher, security report of the images, values and CRD reference, release history |

**From OperatorHub.io.** On a cluster with OLM (OperatorHub.io gives the commands to install it), create the
Subscription; the HCL DXClient licence is accepted here (see step 1 of the quick start):

```yaml
apiVersion: operators.coreos.com/v1alpha1
kind: Subscription
metadata:
  name: dx-delivery-operator
  namespace: operators
spec:
  channel: alpha
  name: dx-delivery-operator
  source: operatorhubio-catalog
  sourceNamespace: olm
  config:
    env:
      - name: DXCLIENT_ACCEPT_LICENSE
        value: "true"
```

**From Artifact Hub.** Open the package page, press *Install* and copy the command: it is the same chart as in the
quick start, published by the verified publisher EUROPESIP. Press *Subscribe* (bell icon) to be told about new versions.

**From the OpenShift console.** The operator is in the OpenShift community catalog (OperatorHub inside the
OpenShift console): search for *DX Delivery Operator* and install it, then accept the DXClient licence in the
Subscription. Steps: [OpenShift and other platforms](docs/openshift.md#install-from-the-openshift-console).

## See it working

| | |
|---|---|
| ![kubectl describe: conditions and history of a Script Application](docs/images/kubectl-describe.png) | **Status you can trust.** Conditions say whether the dependencies are ready, whether DX matches the resource and the content ID in DX. The history records every push: `Created`, `Updated` and `Restored` (someone deleted or edited it in DX, the operator put it back) |
| ![kubectl: WCM library exports, imports and portable bundles](docs/images/kubectl-transfer.png) | **Content between portals.** WCM library exports to OCI artifacts, imports with a dry run first (`DryRun`) and warnings reported, and portable bundles, all as one-shot resources |
| ![Samples 03, 05 and 01 on the page of sample 08](docs/images/showcase.png) | **In the portal.** Three sample Script Applications on one page created by the operator: a DAM image, an application with folders of files and a ConfigMap one |

Videos (English, subtitles EN/ES):

| Video | What you see |
|---|---|
| [DX Delivery Operator: Your Whole Portal, Declared in Git](https://youtu.be/JEFRzCmjCtw) | The operator in a few minutes: applications, pages, DAM and themes declared in Git |
| [DX Delivery Operator: the Complete Tour](https://youtu.be/mY2rUPd9cSU) (9:27) | Every resource, drift correction, imports and exports between portals |
| [Java Portlets on HCL DX Compose Without a Custom Image](https://youtu.be/bvTHifIU8nA) (8:23) | `DXJavaExtension`: a JSR 286 portlet loaded from a registry onto the official image |
| [Lucía's First Day: HCL DX Compose, Truly Integrated with Your Architecture](https://youtu.be/Aj6zETHoi4k) (9:00) | A developer story: from Backstage to an application delivered by the operator |

## Samples

Small applications, each one showing one case. Apply them in a namespace with the DX Secret and
[00-connection.yaml](samples/00-connection.yaml). `kubectl apply -k samples/` applies the ones that need nothing
else (01, 02, 03, 05, 06, 08, 09); the others list their prerequisites in
[samples/kustomization.yaml](samples/kustomization.yaml):

| Sample | What it shows |
|---|---|
| [01-hello](samples/01-hello/hello.yaml) | The smallest one: one HTML file in a ConfigMap, substitutions, a page |
| [02-image](samples/02-image/hello-dx.yaml) | A real React application ([Hello DX](https://github.com/europesip/hcl-dx-scriptapp-helm)) from a bundle image |
| [03-dam](samples/03-dam/dam.yaml) | A logo in the DAM (public) and its URL in the application, which waits for the collection |
| [04-backend-db](samples/04-backend-db/visits.yaml) | A backend ([Go](samples/04-backend-db/visits-api)) with its own PostgreSQL database, published on the DX host; the application waits for it |
| [05-bundle-image](samples/05-bundle-image) | A bundle image with several files in folders (HTML, CSS, JS), the same build for every environment |
| [06-url](samples/06-url/url.yaml) | An application from a `.tar.gz` URL (a GitHub tag), with its SHA256 |
| [07-verify](samples/07-verify/verify.yaml) | `mode: Verify`: only check that an application is in DX (syndicated environments) |
| [08-page](samples/08-page/page.yaml) | One page with three applications, a position and a deletion policy |
| [09-theme](samples/09-theme/theme.yaml) | A theme of its own (the [EUROPESIP sample theme](https://github.com/europesip/hcl-dx-theme-sample), from its release) and a page that uses it |
| [10-wcm-library-import](samples/10-wcm-library-import/wcm-library-import.yaml) | Import the WCM libraries of a ConfigEngine export into a virtual portal, after a dry run |
| [11-xmlaccess](samples/11-xmlaccess/xmlaccess.yaml) | Your own XMLAccess requests, inline or from Git |
| [12-wcm-library-export](samples/12-wcm-library-export/wcm-library-export.yaml) | Export WCM libraries to an OCI artifact in a registry |
| [13-dx-export](samples/13-dx-export/dx-export.yaml) | A portable bundle: pages, Portal Site and WCM libraries in one artifact |
| [14-wcm-admin-task](samples/14-wcm-admin-task/wcm-admin-task.yaml) | The WCM member fixer and workflow checker, in report mode |
| [15-dx-core](samples/15-dx-core/dx-core.yaml) | DX Core (traditional DX on WebSphere): its connection, the export of a site with its theme, and its import into another portal |
| [16-java-portlet](samples/16-java-portlet) | A JSR 286 portlet (EUROPESIP Showcase, public on ghcr.io) from a registry onto the official Web Engine image, on its own page (`DXJavaExtension`) |

## GitOps with Argo CD

The resources are plain Kubernetes objects: put them in Git and point an Argo CD Application at them. Argo CD
applies them; the operator does the work in DX and reports it in the status. Add the health checks of
[examples/argocd](examples/argocd) so Argo CD shows them as Progressing, Healthy or Degraded. Releasing a new version
of an application is then a commit that changes its image tag (or digest).

## Why an operator, not a Helm Job

| | Helm chart with a DXClient Job | Operator |
|---|---|---|
| Push the application | On every install/upgrade, always | **Only when something changed** (hash of files and settings) |
| Know if it is in DX | No (log of a finished Job) | **Yes**: status, conditions, events, `kubectl get` |
| Deleted or edited in DX, DX reinstalled | Unnoticed | **Detected and restored** on the next check |
| Pages, DAM, database | Custom scripts per application | **Declarative resources**, reusable |
| Same build in every environment | Values baked into the build or the chart | `substitutions` per environment |
| Order (backend first) | Hook weights | `dependsOn`, waits and retries |
| Remove from DX on uninstall | Manual | `deletionPolicy: Delete` |
| GitOps (Argo CD) | Hooks re-run on every sync, no health | Plain resources with **health** |
| Concurrent pushes to one DX | Jobs can collide | **Serialised** by the operator |

The Helm chart is still a good choice for a single application installed once. The story behind the operator:
[Why an operator](docs/why.md).

## Platforms

| | |
|---|---|
| **DX** | DX Compose (default, tested on CF239); [DX Core](docs/dx-core.md) (`runtime: core`); traditional DX on WebSphere as source or target of exports and imports |
| **Kubernetes** | 1.27 or later (the minimum of the OLM bundle); tested on k3s with Kubernetes 1.35. The same chart runs on **OpenShift** (`restricted-v2`, no fixed UID, OpenShift service CA) without extra values, but it **has not been tested on OpenShift yet**: [OpenShift and other platforms](docs/openshift.md) |
| **Install** | Helm chart `oci://ghcr.io/europesip/charts/dx-delivery-operator`; an OLM bundle generated from it (`make bundle`) is published on [OperatorHub.io](https://operatorhub.io/operator/dx-delivery-operator) and the chart on [Artifact Hub](https://artifacthub.io/packages/helm/dx-delivery-operator/dx-delivery-operator) ([which one to use](#install-from-a-catalog-operatorhubio-or-artifact-hub)); and in the OpenShift community catalog ([details](docs/openshift.md#operatorhub-olm-bundle)) |
| **Databases** (`DXDatabase`) | PostgreSQL, Oracle, SQL Server (existing servers) |

## Documentation

| | |
|---|---|
| [Getting started](docs/getting-started.md) | Install, connect and deliver a first application in about 10 minutes |
| [Features](docs/features.md) | Every resource and what the operator does with it |
| [How it works](docs/how-it-works.md) | The pieces, the reconciliation loop of each resource, concurrency, status and events |
| [Guide: migrate a portal, XMLAccess](docs/migration-guide.md) | Libraries, Portal Site, pages, themes and XMLAccess requests |
| [Portable bundles](docs/portable-bundles.md) · [Artifact annotations](docs/artifact-annotations.md) | The `DXExport` format and the annotations every artifact carries |
| [Java extensions](docs/java-extensions.md) | `DXJavaExtension`: custom Java on the official Web Engine image |
| [WCM maintenance modules](docs/wcm-admin-tasks.md) · [DX Core](docs/dx-core.md) · [OpenShift](docs/openshift.md) | Specific cases |
| [Restrictions and limitations](docs/limitations.md) · [Secret fields](docs/secret-fields.md) | What DX allows; whose credentials go where |
| [Troubleshooting](docs/troubleshooting.md) · [Uninstall and cleanup](docs/uninstall.md) | Every status reason and its fix; removing resources, the operator and the CRDs |
| [API reference](docs/reference.md) | Every field of every resource, generated from the CRDs |
| [How we work](docs/workflow.md) | Issues, the project board and the specs |

The same pages are published as TechDocs in Backstage (`mkdocs.yml`).

## Restrictions and limitations

The important ones (all of them in [docs/limitations.md](docs/limitations.md)):

- **The main HTML file must be a complete document** (`<html><head>…</head><body>…</body></html>`): DXClient keeps
  the `<link>` and `<script>` of the `<head>` and the content of the `<body>`.
- **Each file is limited to 4.5 MB** (one WCM element); the operator refuses bigger files before touching DX.
- **Anonymous pages** need anonymous users to have the User role on the Script Application Library.
- A Script Application restored after being **deleted** in DX gets a **new content ID**; its pages are rebuilt.
- Changing the **list of applications of a page** recreates the page.
- **Push or syndication, per environment**: where content arrives by syndication, use `mode: Verify`.
- Edits made in DX to managed objects are **overwritten** (`driftPolicy: Restore`); use `Report` where people edit
  in DX.
- **WCM library imports**: uploads of at most 500 MB, file names without spaces, 20-minute requests (handled with
  chunks); Portal Site is never imported unless asked.

## Uninstall and cleanup

Delete your resources **before** the operator: Script Applications, pages, DAM collections, themes, databases,
Java extensions and XMLAccess resources carry a finalizer, and without the operator they stay in `Terminating`.
`deletionPolicy` decides what happens in DX: `Retain` (default) leaves the object in DX, `Delete` removes it (and
drops the database of a `DXDatabase`); it needs the DXConnection, so delete the DXConnection last.

```bash
kubectl -n dxop-samples delete dxjavaextensions,dxpages,dxscriptapplications,dxthemes,dxdamcollections,dxdatabases,dxxmlaccesses --all --wait
kubectl -n dxop-samples delete dxconnections --all
helm uninstall dxop -n dxop-system          # OLM: delete the Subscription and the CSV
kubectl get crd -o name | grep '\.dx\.europesip\.com$' | xargs kubectl delete   # optional: deletes every resource of these kinds
```

Helm and OLM never delete the CRDs. Details, stuck finalizers and OLM: [Uninstall and cleanup](docs/uninstall.md).

## Troubleshooting

Each resource shows a `Ready` condition with a **reason** (column `REASON` of `kubectl get`) and a message, plus
events. The most common ones:

| Reason | Cause | Fix |
|---|---|---|
| `DXClientUnavailable` (DXConnection) | The HCL DXClient licence was not accepted | Helm: `--set dxclient.acceptLicense=true`. OLM/OpenShift: `DXCLIENT_ACCEPT_LICENSE=true` in `spec.config.env` of the Subscription |
| `SecretError` (DXConnection) | The credentials or CA Secret is missing or lacks its keys | `username` and `password` (CA: `ca.crt`) in the namespace of the DXConnection |
| `LoginFailed` (DXConnection) | DX not reachable, untrusted certificate, or wrong credentials | Check `url` from the cluster; add `tlsCASecret`; check the user |
| `Waiting` | The DXConnection or a `dependsOn` is not ready yet | Read the message; normal for the first minute |
| `SourceError`, `InvalidSource` | Image, ConfigMap or URL not readable; no main HTML file or a file over 4.5 MB | Fix the source or its `pullSecrets` |
| `PushFailed`, `DXError`, `XMLAccessFailed` | DX refused the push, a REST call or an XMLAccess request | The message has DX's answer; usually the rights of the DX user |

All reasons of every resource: [Troubleshooting](docs/troubleshooting.md).

## Security

- The DX credentials stay in Secrets. DXClient gets them in its configuration file during each push (never on a
  command line) and the file is removed afterwards; passwords are redacted from logs.
- The operator runs as a non-root user without privileges and needs a DX user with the rights of what you declare.
- Values of `substitutions` end up in files every visitor can download: never put credentials there.

**RBAC is cluster-wide.** The Helm chart binds a **ClusterRole** to the operator, and the OLM bundle asks for the
same rules as `clusterPermissions`. `watchNamespaces` (Helm) or the OperatorGroup (OLM) limits the namespaces the
operator **watches and caches**, not what its ServiceAccount is allowed to do: the rules below apply in every
namespace. Namespace-scoped RBAC is not offered yet. The sensitive rules and what they are for:

| Rule | What it is for |
|---|---|
| Secrets: get, list, watch | Read the DX credentials (`portalCredentialsSecret`), the CA (`tlsCASecret`), the database administrator of `DXDatabase`, pull secrets and `substitutions` taken from Secrets |
| Secrets: create, update, patch | Write the output Secret of `DXDatabase` (connection details for the backend) and the key of the Java extensions startup hook (`<release>-startup-hook`) |
| ConfigMaps: create, update, patch | Keep DX's answers of `DXXMLAccess` and the reports of `DXWCMAdminTask` |
| StatefulSets: patch | `DXJavaExtension`: roll the Web Engine out when an extension changes (an annotation on its pod template) |
| Pods, PersistentVolumeClaims: patch | `DXJavaExtension` delivery `startupHook`: mark the Web Engine pods served and the startup volume seeded |
| Jobs: create, delete | `DXJavaExtension` delivery `startupHook`: a short Job writes the startup script on the volume of the HCL chart |
| Namespaces, MutatingWebhookConfigurations, EndpointSlices: read | `DXJavaExtension`: check the namespace label and that the webhook is registered and answering |
| Deployments, StatefulSets, Jobs: read | `dependsOn`: wait for the backend before pushing |

With `javaExtensions.enabled=true` (Helm; always registered by the OLM bundle, with `failurePolicy: Ignore`) a
**mutating admission webhook** adds the init container that copies the extensions to the Web Engine pods, only in
namespaces labelled `dx.europesip.com/java-extensions=enabled`.

Report vulnerabilities privately: [SECURITY.md](SECURITY.md).

## Development

```bash
make manifests generate && ./hack/sync-chart.sh   # after changing api/
go test ./internal/...
make install                                      # the CRDs into the current cluster
DXCLIENT_HOME=<dxclient folder> DXCLIENT_ACCEPT_LICENSE=true go run ./cmd --leader-elect=false
make bundle                                       # the OLM bundle, from the chart
```

To run it outside a container, extract `/dxclient` from the DXClient image (`crane export ... | tar -x dxclient`) and
use Node.js 24. Renamed in 0.13.0 (it was *HCL DX Script Application operator* until 0.12.x; same API):
[upgrading from 0.12.x](CHANGELOG.md#0130--2026-11-23).

## Licence

MIT ([LICENSE](LICENSE)) for this repository. The operator image contains HCL DXClient under HCL's licence
([LICENSE-DXClient.md](LICENSE-DXClient.md)). HCL, HCL Digital Experience and DXClient are trademarks of HCL
Technologies Ltd. Made by [EUROPESIP](https://www.europesip.com).

**Attribution:** any copy or redistribution of this code, modified or not (also when it is reworked with AI tools), must keep the copyright notice (`Copyright (c) 2026 EUROPESIP`) and the MIT licence text.
