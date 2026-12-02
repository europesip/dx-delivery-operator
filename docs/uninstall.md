# Uninstall and cleanup

**English** · [Español](uninstall.es.md) · [README](https://github.com/europesip/dx-delivery-operator#readme)

Remove things in this order: **your resources first, then the operator, then (optionally) the CRDs.** The operator
puts a finalizer (`dx.europesip.com/finalizer`) on Script Applications, pages, DAM collections, themes, databases,
Java extensions and XMLAccess resources, so that it can clean up DX when they are deleted. If the operator is
removed first, those resources stay in `Terminating` until someone removes the finalizer by hand.

## 1 · What deleting a resource does in DX: `deletionPolicy`

| Resource | `Retain` (default) | `Delete` |
|---|---|---|
| `DXScriptApplication` | The application stays in DX | Removed from the Script Application Library (never in `mode: Verify`) |
| `DXPage` | The page stays in DX | The page is deleted |
| `DXDamCollection` | The collection and its assets stay in the DAM | The collection is deleted |
| `DXTheme` | The theme stays in DX | Its WebDAV folder and registration are removed |
| `DXDatabase` | The database and its user stay on the server | The database and the user are dropped (**data loss**) |

Other resources: deleting a `DXJavaExtension` unregisters its portlets (when it registered them) and rolls the
Web Engine out without it; deleting a `DXXMLAccess` runs its `cleanup` request, if it has one (given up after 10
minutes). One-shot imports and exports leave in DX what they did. `DXConnection` has no finalizer.

With `Delete`, the operator needs the **DXConnection and its Secret** to remove the object from DX: delete the
resources **before** the DXConnection. A resource whose deletion keeps failing (event `UndeployFailed` or
`DeleteFailed`) is retried; to let it go and leave the object in DX, set `deletionPolicy: Retain` on it.

## 2 · Delete your resources

Per namespace, while the operator is still running:

```bash
NS=dxop-samples
kubectl -n $NS delete dxjavaextensions,dxpages,dxscriptapplications,dxthemes,dxdamcollections,dxdatabases --all --wait
kubectl -n $NS delete dxxmlaccesses,dxwcmlibraryimports,dxwcmlibraryexports,dxexports,dxwcmadmintasks --all --wait
kubectl -n $NS delete dxconnections --all
kubectl -n $NS delete secret dx-admin dx-ca --ignore-not-found
```

With Argo CD, delete the Application with cascade (the default) and the same applies: resources first, the
operator keeps running.

If the operator is already gone and a resource is stuck in `Terminating`, remove its finalizer (nothing is cleaned
up in DX then):

```bash
kubectl -n $NS patch dxscriptapplication <name> --type merge -p '{"metadata":{"finalizers":null}}'
```

## 3 · Uninstall the operator

**Helm:**

```bash
helm uninstall dxop -n dxop-system
kubectl delete namespace dxop-system
```

This removes the Deployment, RBAC, Services and, with `javaExtensions.enabled`, the admission webhook and its
certificate. Web Engine pods started from now on have no Java extensions.

**OLM (OperatorHub.io, OpenShift):** delete the Subscription and the ClusterServiceVersion (on OpenShift:
*Operators › Installed Operators › DX Delivery Operator › Uninstall Operator*):

```bash
kubectl -n operators delete subscription dx-delivery-operator
kubectl -n operators delete csv -l operators.coreos.com/dx-delivery-operator.operators
```

## 4 · Remove the CRDs (optional)

Neither Helm (the CRDs are in the `crds/` folder of the chart) nor OLM delete the CRDs, so your resources survive
an uninstall and a reinstall. Deleting a CRD **deletes every resource of that kind in every namespace**: do it only
after step 2.

```bash
kubectl get crd -o name | grep '\.dx\.europesip\.com$' | xargs kubectl delete
```

## What stays behind

- In DX: everything with `deletionPolicy: Retain`, and whatever imports, exports and XMLAccess requests did.
- In your registries: the artifacts pushed by exports.
- In the cluster: the Secrets written by the operator (`outputSecretName` of `DXDatabase`, owned by the resource and
  removed with it) and the ConfigMaps of `DXXMLAccess` output (owned too). Secrets you created stay.
