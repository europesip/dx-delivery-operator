# Getting started: your first Script Application in 10 minutes

**English** · [Español](getting-started.es.md) · [README](https://github.com/europesip/dx-delivery-operator#readme)

This guide installs the operator, connects it to your DX and delivers
[sample 01](https://github.com/europesip/dx-delivery-operator/blob/main/samples/01-hello/hello.yaml): one HTML file
from a ConfigMap and a page that shows it. It needs **no registry, no image build and no database**, so the only
things that can go wrong are the installation and the connection to DX, and both are reported in Kubernetes.

## Prerequisites

| | |
|---|---|
| **DX** | HCL DX Compose (tested on CF239) reachable over HTTPS from the cluster where the operator runs. DX Core works too ([DX Core](dx-core.md)) |
| **DX user** | A DX administrator for this guide (pages are created with XMLAccess). For Script Applications alone, Editor on the Script Application Library is enough |
| **Kubernetes** | 1.27 or later (the minimum declared in the OLM bundle; tested on k3s with Kubernetes 1.35). OpenShift 4.16 or later from the community catalog ([OpenShift](openshift.md)) |
| **Tools** | `kubectl`, and Helm 3.8 or later for the Helm install (OCI charts) |
| **Network** | The nodes pull public images from `ghcr.io` (no login). The operator pod opens HTTPS connections to DX |

## 1 · Install the operator

The operator image includes **HCL DXClient**, HCL software under its own licence
([LICENSE-DXClient.md](https://github.com/europesip/dx-delivery-operator/blob/main/LICENSE-DXClient.md)). Read it
(`docker run --rm hclcr.io/dx-public/dxclient:v95_CF239_20261103-1404 /dxclient/bin/dxclient accept-license`) and
accept it in one of the two ways below; until then the operator runs but never calls DXClient.

**With Helm** (any Kubernetes):

```bash
helm upgrade --install dxop oci://ghcr.io/europesip/charts/dx-delivery-operator --version 0.18.0 \
  -n dxop-system --create-namespace --set dxclient.acceptLicense=true
kubectl -n dxop-system rollout status deploy/dxop-dx-delivery-operator
```

**With OLM** (OperatorHub.io or OpenShift): create a Subscription and accept the licence in its `spec.config.env`.
On OpenShift use `source: community-operators` and `sourceNamespace: openshift-marketplace`
([OpenShift](openshift.md#install-from-the-openshift-console)); the console offers the same.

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

Check: `kubectl get crd | grep dx.europesip.com` lists 12 CRDs, and the operator pod is `Running`.

## 2 · Connect to DX

Create a namespace for the samples and the Secret with the DX user:

```bash
kubectl create namespace dxop-samples
kubectl -n dxop-samples create secret generic dx-admin \
  --from-literal=username='<DX admin>' --from-literal=password='<password>'
```

Only if the certificate of DX is **self-signed or from a private CA**, also create the CA Secret (the key must be
`ca.crt`) and uncomment `tlsCASecret` in the connection:

```bash
kubectl -n dxop-samples create secret generic dx-ca --from-file=ca.crt=dx-ca.crt
```

Download [samples/00-connection.yaml](https://github.com/europesip/dx-delivery-operator/blob/main/samples/00-connection.yaml),
set `url` to your DX host (scheme and host only, for example `https://dx.example.com`, without `/wps/portal`) and
apply it:

```bash
curl -sLO https://raw.githubusercontent.com/europesip/dx-delivery-operator/main/samples/00-connection.yaml
# edit url (and tlsCASecret if you created dx-ca)
kubectl -n dxop-samples apply -f 00-connection.yaml
kubectl -n dxop-samples get dxconnection dx -o wide
```

Within a few seconds:

```text
NAME   URL                      RUNTIME   READY   MESSAGE                                                  AGE
dx     https://dx.example.com   compose   True    signed in to https://dx.example.com as wpsadmin          20s
```

`READY False`? The `MESSAGE` column says why; see [Troubleshooting](troubleshooting.md#dxconnection) (wrong
credentials, certificate, licence not accepted).

## 3 · Deliver the hello application and its page

```bash
kubectl -n dxop-samples apply -f https://raw.githubusercontent.com/europesip/dx-delivery-operator/main/samples/01-hello/hello.yaml
kubectl -n dxop-samples get dxscriptapplications,dxpages
```

The first push takes about a minute (DXClient runs inside the operator pod). Then:

```text
NAME                                              WCM NAME   READY   REASON    LAST PUSH   AGE
dxscriptapplication.dx.europesip.com/dxop-hello              True    Created   40s         55s

NAME                                    UNIQUE NAME                        READY   REASON    AGE
dxpage.dx.europesip.com/dxop-hello      dxop.dxop-samples.dxop-hello       True    Created   55s
```

`kubectl -n dxop-samples get dxpage dxop-hello -o wide` shows the URL of the page (column `URL`): open it in DX,
signed in, to see the application. While the page waits for the content ID of the application, it shows
`READY False` with reason `Waiting`: that is normal for the first minute.

Now try what the operator is for:

- **Change something**: edit the `GREETING` substitution (`kubectl -n dxop-samples edit dxapp dxop-hello`); the
  operator pushes again (reason `Updated`).
- **Delete it in DX** (the application in the Script Application Library, or the page): at the next resync (2
  minutes with `resyncInterval: 2m` of the sample) the operator puts it back (reason `Restored`).
- **Force a check now**:
  `kubectl -n dxop-samples annotate dxapp dxop-hello dx.europesip.com/reconcile="$(date +%s)" --overwrite`.

## 4 · If something does not work

| Look at | Command |
|---|---|
| The status of the resource (conditions, message, history) | `kubectl -n dxop-samples describe dxapp dxop-hello` |
| The events of the namespace | `kubectl -n dxop-samples get events --sort-by=.lastTimestamp` |
| The operator log (Helm install) | `kubectl -n dxop-system logs deploy/dxop-dx-delivery-operator` |
| The operator log (OLM install) | `kubectl -n operators logs deploy/dx-delivery-operator` |

Every reason and what to do about it: [Troubleshooting](troubleshooting.md). To remove everything again:
[Uninstall and cleanup](uninstall.md).

## Next steps

- The other samples: `kubectl apply -k samples/` applies the ones that need nothing else (a bundle image, DAM, a
  URL, a page with three applications, a theme); the rest list their prerequisites in
  [samples/kustomization.yaml](https://github.com/europesip/dx-delivery-operator/blob/main/samples/kustomization.yaml).
- [Features](features.md) and the [API reference](reference.md); [GitOps with Argo CD](https://github.com/europesip/dx-delivery-operator/tree/main/examples/argocd).

## A real-world example (illustrative)

What a real application usually looks like: a built application in an image of your own registry, an API it calls
(`dependsOn` waits for its Deployment) and a page. **It is not runnable as-is**: `ghcr.io/acme/time-off` and the
`time-off-api` Deployment stand for your own application and backend.

```yaml
apiVersion: dx.europesip.com/v1alpha1
kind: DXScriptApplication
metadata: { name: time-off }
spec:
  connectionRef: { name: dx }
  source:
    image: { ref: ghcr.io/acme/time-off:2.3.0, path: /app }   # your built app (dist/) in an image
  wcm: { title: "Time off" }
  substitutions:
    - { name: API_URL, value: /time-off-api }                 # ${API_URL} in the files
  dependsOn:
    - { kind: Deployment, name: time-off-api }                # push only when your backend is up
---
apiVersion: dx.europesip.com/v1alpha1
kind: DXPage
metadata: { name: time-off }
spec:
  connectionRef: { name: dx }
  titles: { en: "Time off", es: "Vacaciones" }
  applications: [{ name: time-off }]
```

Runnable versions of each piece: [sample 02](https://github.com/europesip/dx-delivery-operator/blob/main/samples/02-image/hello-dx.yaml)
(an application from a public image) and [sample 04](https://github.com/europesip/dx-delivery-operator/blob/main/samples/04-backend-db/visits.yaml)
(a backend with its database and `dependsOn`).
