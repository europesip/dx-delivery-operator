# DX Delivery Operator

**English** · [Español](index.es.md) · [Source on GitHub](https://github.com/europesip/dx-delivery-operator)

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

![kubectl showing the applications, pages and theme of an intranet, all in sync](images/kubectl-get.png)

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

Every resource, in detail: [Features](features.md) · every field: [API reference](reference.md).

## Quick start

A first success in about 10 minutes, with [sample 01](https://github.com/europesip/dx-delivery-operator/blob/main/samples/01-hello/hello.yaml) (one HTML file in a
ConfigMap and a page: no registry, no image build, no database). The full walk-through, with the OLM install and
what to do when a step fails: [Getting started](getting-started.md).

Requirements: HCL DX Compose (tested on CF239) reachable over HTTPS from the cluster, a DX administrator user,
Kubernetes 1.27 or later (tested on 1.35), Helm 3.8 or later. **No registry login**: the chart and the images are
public.

1. **Install.** The operator image includes HCL DXClient, HCL software under its own licence
   ([LICENSE-DXClient.md](https://github.com/europesip/dx-delivery-operator/blob/main/LICENSE-DXClient.md)): read it (`docker run --rm hclcr.io/dx-public/dxclient:v95_CF239_20261103-1404 /dxclient/bin/dxclient accept-license`) and accept it.
   With OLM (OperatorHub.io, OpenShift) the licence is accepted in the Subscription instead
   ([Getting started](getting-started.md)).

   ```bash
   helm upgrade --install dxop oci://ghcr.io/europesip/charts/dx-delivery-operator --version 0.18.0 \
     -n dxop-system --create-namespace --set dxclient.acceptLicense=true
   ```

2. **Connect to DX.** Create the namespace and the Secret with the DX user, then apply
   [samples/00-connection.yaml](https://github.com/europesip/dx-delivery-operator/blob/main/samples/00-connection.yaml) with `url` set to your DX host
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

   Every reason and its fix: [Troubleshooting](troubleshooting.md).

A real application usually comes from an image of your own registry, calls a backend and waits for it
(`dependsOn`): see the illustrative [real-world example](getting-started.md#a-real-world-example-illustrative)
and samples [02](https://github.com/europesip/dx-delivery-operator/blob/main/samples/02-image/hello-dx.yaml) and [04](https://github.com/europesip/dx-delivery-operator/blob/main/samples/04-backend-db/visits.yaml).

Values of the chart: [values.yaml](https://github.com/europesip/dx-delivery-operator/blob/main/charts/dx-delivery-operator/values.yaml) (for example `watchNamespaces`).
Step-by-step guides: [Migrate a portal](migration-guide.md) · [Java extensions](java-extensions.md) ·
[DX Core](dx-core.md).

## See it working

| | |
|---|---|
| ![kubectl describe: conditions and history of a Script Application](images/kubectl-describe.png) | **Status you can trust.** Conditions say whether the dependencies are ready, whether DX matches the resource and the content ID in DX. The history records every push: `Created`, `Updated` and `Restored` (someone deleted or edited it in DX, the operator put it back) |
| ![kubectl: WCM library exports, imports and portable bundles](images/kubectl-transfer.png) | **Content between portals.** WCM library exports to OCI artifacts, imports with a dry run first (`DryRun`) and warnings reported, and portable bundles, all as one-shot resources |
| ![Samples 03, 05 and 01 on the page of sample 08](images/showcase.png) | **In the portal.** Three sample Script Applications on one page created by the operator: a DAM image, an application with folders of files and a ConfigMap one |

Video: [Java portlets on HCL DX Compose without a custom image](https://youtu.be/bvTHifIU8nA) (8 min, subtitles EN/ES).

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

Helm and OLM never delete the CRDs. Details, stuck finalizers and OLM: [Uninstall and cleanup](uninstall.md).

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

All reasons of every resource: [Troubleshooting](troubleshooting.md).

## Platforms

| | |
|---|---|
| **DX** | DX Compose (default, tested on CF239); [DX Core](dx-core.md) (`runtime: core`); traditional DX on WebSphere as source or target of exports and imports |
| **Kubernetes** | 1.27 or later (the minimum of the OLM bundle); tested on k3s with Kubernetes 1.35. The same chart runs on **OpenShift** (`restricted-v2`, no fixed UID, OpenShift service CA) without extra values, but it **has not been tested on OpenShift yet**: [OpenShift and other platforms](openshift.md) |
| **Install** | Helm chart `oci://ghcr.io/europesip/charts/dx-delivery-operator`; an OLM bundle generated from it (`make bundle`) is published on [OperatorHub.io](https://operatorhub.io/operator/dx-delivery-operator); and in the OpenShift community catalog ([details](openshift.md#operatorhub-olm-bundle)) |
| **Databases** (`DXDatabase`) | PostgreSQL, Oracle, SQL Server (existing servers) |

## Documentation

| | |
|---|---|
| [Getting started](getting-started.md) | Install, connect and deliver a first application in about 10 minutes |
| [Features](features.md) | Every resource and what the operator does with it |
| [How it works](how-it-works.md) | The pieces, the reconciliation loop of each resource, concurrency, status and events |
| [Guide: migrate a portal, XMLAccess](migration-guide.md) | Libraries, Portal Site, pages, themes and XMLAccess requests |
| [Portable bundles](portable-bundles.md) · [Artifact annotations](artifact-annotations.md) | The `DXExport` format and the annotations every artifact carries |
| [Java extensions](java-extensions.md) | `DXJavaExtension`: custom Java on the official Web Engine image |
| [WCM maintenance modules](wcm-admin-tasks.md) · [DX Core](dx-core.md) · [OpenShift](openshift.md) | Specific cases |
| [Restrictions and limitations](limitations.md) · [Secret fields](secret-fields.md) | What DX allows; whose credentials go where |
| [Troubleshooting](troubleshooting.md) · [Uninstall and cleanup](uninstall.md) | Every status reason and its fix; removing resources, the operator and the CRDs |
| [API reference](reference.md) | Every field of every resource, generated from the CRDs |
| [How we work](workflow.md) | Issues, the project board and the specs |

The same pages are published as TechDocs in Backstage (`mkdocs.yml`).

## Licence

MIT ([LICENSE](https://github.com/europesip/dx-delivery-operator/blob/main/LICENSE)) for this repository. The operator image contains HCL DXClient under HCL's licence
([LICENSE-DXClient.md](https://github.com/europesip/dx-delivery-operator/blob/main/LICENSE-DXClient.md)). HCL, HCL Digital Experience and DXClient are trademarks of HCL
Technologies Ltd. Made by [EUROPESIP](https://www.europesip.com).
