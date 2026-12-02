# Primeros pasos: tu primera Script Application en 10 minutos

[English](getting-started.md) · **Español** · [README](https://github.com/europesip/dx-delivery-operator/blob/main/README.es.md)

Esta guía instala el operador, lo conecta con tu DX y entrega el
[ejemplo 01](https://github.com/europesip/dx-delivery-operator/blob/main/samples/01-hello/hello.yaml): un fichero
HTML desde un ConfigMap y una página que lo muestra. **No necesita registro, ni compilar imágenes, ni base de
datos**, así que lo único que puede fallar es la instalación y la conexión con DX, y las dos se ven en Kubernetes.

## Requisitos

| | |
|---|---|
| **DX** | HCL DX Compose (probado con CF239) accesible por HTTPS desde el clúster donde corre el operador. También DX Core ([DX Core](dx-core.es.md)) |
| **Usuario de DX** | Un administrador de DX para esta guía (las páginas se crean con XMLAccess). Para Script Applications solas basta con Editor en la Script Application Library |
| **Kubernetes** | 1.27 o posterior (el mínimo que declara el bundle de OLM; probado en k3s con Kubernetes 1.35). OpenShift 4.16 o posterior desde el catálogo community ([OpenShift](openshift.es.md)) |
| **Herramientas** | `kubectl`, y Helm 3.8 o posterior para instalar con Helm (charts OCI) |
| **Red** | Los nodos descargan imágenes públicas de `ghcr.io` (sin login). El pod del operador abre conexiones HTTPS con DX |

## 1 · Instalar el operador

La imagen del operador incluye **HCL DXClient**, software de HCL con su propia licencia
([LICENSE-DXClient.md](https://github.com/europesip/dx-delivery-operator/blob/main/LICENSE-DXClient.md)). Léela
(`docker run --rm hclcr.io/dx-public/dxclient:v95_CF239_20261103-1404 /dxclient/bin/dxclient accept-license`) y
acéptala de una de las dos formas siguientes; hasta entonces el operador arranca pero nunca llama a DXClient.

**Con Helm** (cualquier Kubernetes):

```bash
helm upgrade --install dxop oci://ghcr.io/europesip/charts/dx-delivery-operator --version 0.17.2 \
  -n dxop-system --create-namespace --set dxclient.acceptLicense=true
kubectl -n dxop-system rollout status deploy/dxop-dx-delivery-operator
```

**Con OLM** (OperatorHub.io u OpenShift): crea una Subscription y acepta la licencia en su `spec.config.env`. En
OpenShift usa `source: community-operators` y `sourceNamespace: openshift-marketplace`
([OpenShift](openshift.es.md)); la consola ofrece lo mismo.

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

Comprobación: `kubectl get crd | grep dx.europesip.com` lista 12 CRD y el pod del operador está `Running`.

## 2 · Conectar con DX

Crea un namespace para los ejemplos y el Secret con el usuario de DX:

```bash
kubectl create namespace dxop-samples
kubectl -n dxop-samples create secret generic dx-admin \
  --from-literal=username='<administrador de DX>' --from-literal=password='<contraseña>'
```

Solo si el certificado de DX es **autofirmado o de una CA privada**, crea también el Secret de la CA (la clave debe
ser `ca.crt`) y descomenta `tlsCASecret` en la conexión:

```bash
kubectl -n dxop-samples create secret generic dx-ca --from-file=ca.crt=dx-ca.crt
```

Descarga [samples/00-connection.yaml](https://github.com/europesip/dx-delivery-operator/blob/main/samples/00-connection.yaml),
pon en `url` el host de tu DX (solo esquema y host, por ejemplo `https://dx.example.com`, sin `/wps/portal`) y
aplícalo:

```bash
curl -sLO https://raw.githubusercontent.com/europesip/dx-delivery-operator/main/samples/00-connection.yaml
# edita url (y tlsCASecret si creaste dx-ca)
kubectl -n dxop-samples apply -f 00-connection.yaml
kubectl -n dxop-samples get dxconnection dx -o wide
```

En unos segundos:

```text
NAME   URL                      RUNTIME   READY   MESSAGE                                                  AGE
dx     https://dx.example.com   compose   True    signed in to https://dx.example.com as wpsadmin          20s
```

¿`READY False`? La columna `MESSAGE` dice por qué; mira [Resolución de problemas](troubleshooting.es.md#dxconnection)
(credenciales, certificado, licencia sin aceptar).

## 3 · Entregar la aplicación hello y su página

```bash
kubectl -n dxop-samples apply -f https://raw.githubusercontent.com/europesip/dx-delivery-operator/main/samples/01-hello/hello.yaml
kubectl -n dxop-samples get dxscriptapplications,dxpages
```

La primera subida tarda alrededor de un minuto (DXClient corre dentro del pod del operador). Después:

```text
NAME                                              WCM NAME   READY   REASON    LAST PUSH   AGE
dxscriptapplication.dx.europesip.com/dxop-hello              True    Created   40s         55s

NAME                                    UNIQUE NAME                        READY   REASON    AGE
dxpage.dx.europesip.com/dxop-hello      dxop.dxop-samples.dxop-hello       True    Created   55s
```

`kubectl -n dxop-samples get dxpage dxop-hello -o wide` muestra la URL de la página (columna `URL`): ábrela en DX,
con sesión iniciada, para ver la aplicación. Mientras la página espera el content ID de la aplicación, aparece
`READY False` con el motivo `Waiting`: es normal durante el primer minuto.

Ahora prueba para qué sirve el operador:

- **Cambia algo**: edita la sustitución `GREETING` (`kubectl -n dxop-samples edit dxapp dxop-hello`); el operador
  la vuelve a subir (motivo `Updated`).
- **Bórrala en DX** (la aplicación en la Script Application Library, o la página): en la siguiente comprobación (2
  minutos con el `resyncInterval: 2m` del ejemplo) el operador la vuelve a poner (motivo `Restored`).
- **Fuerza una comprobación ahora**:
  `kubectl -n dxop-samples annotate dxapp dxop-hello dx.europesip.com/reconcile="$(date +%s)" --overwrite`.

## 4 · Si algo no funciona

| Dónde mirar | Comando |
|---|---|
| El estado del recurso (condiciones, mensaje, historial) | `kubectl -n dxop-samples describe dxapp dxop-hello` |
| Los eventos del namespace | `kubectl -n dxop-samples get events --sort-by=.lastTimestamp` |
| El log del operador (instalación con Helm) | `kubectl -n dxop-system logs deploy/dxop-dx-delivery-operator` |
| El log del operador (instalación con OLM) | `kubectl -n operators logs deploy/dx-delivery-operator` |

Cada motivo y qué hacer: [Resolución de problemas](troubleshooting.es.md). Para quitarlo todo:
[Desinstalar y limpiar](uninstall.es.md).

## Siguientes pasos

- Los demás ejemplos: `kubectl apply -k samples/` aplica los que no necesitan nada más (una imagen bundle, DAM, una
  URL, una página con tres aplicaciones, un tema); el resto indican sus requisitos en
  [samples/kustomization.yaml](https://github.com/europesip/dx-delivery-operator/blob/main/samples/kustomization.yaml).
- [Funciones](features.es.md) y la [referencia de la API](reference.md); [GitOps con Argo CD](https://github.com/europesip/dx-delivery-operator/tree/main/examples/argocd).

## Un ejemplo real (ilustrativo)

Cómo suele ser una aplicación real: la aplicación compilada en una imagen de tu propio registro, una API a la que
llama (`dependsOn` espera a su Deployment) y una página. **No funciona tal cual**: `ghcr.io/acme/time-off` y el
Deployment `time-off-api` representan tu propia aplicación y tu backend.

```yaml
apiVersion: dx.europesip.com/v1alpha1
kind: DXScriptApplication
metadata: { name: time-off }
spec:
  connectionRef: { name: dx }
  source:
    image: { ref: ghcr.io/acme/time-off:2.3.0, path: /app }   # tu aplicación compilada (dist/) en una imagen
  wcm: { title: "Time off" }
  substitutions:
    - { name: API_URL, value: /time-off-api }                 # ${API_URL} en los ficheros
  dependsOn:
    - { kind: Deployment, name: time-off-api }                # subir solo cuando tu backend esté listo
---
apiVersion: dx.europesip.com/v1alpha1
kind: DXPage
metadata: { name: time-off }
spec:
  connectionRef: { name: dx }
  titles: { en: "Time off", es: "Vacaciones" }
  applications: [{ name: time-off }]
```

Versiones que sí funcionan de cada pieza: [ejemplo 02](https://github.com/europesip/dx-delivery-operator/blob/main/samples/02-image/hello-dx.yaml)
(una aplicación desde una imagen pública) y [ejemplo 04](https://github.com/europesip/dx-delivery-operator/blob/main/samples/04-backend-db/visits.yaml)
(un backend con su base de datos y `dependsOn`).
