# Desinstalar y limpiar

[English](uninstall.md) · **Español** · [README](https://github.com/europesip/dx-delivery-operator/blob/main/README.es.md)

Quita las cosas en este orden: **primero tus recursos, después el operador y al final (si quieres) las CRD.** El
operador pone un finalizer (`dx.europesip.com/finalizer`) en las Script Applications, páginas, colecciones de DAM,
temas, bases de datos, extensiones Java y recursos XMLAccess, para poder limpiar DX cuando se borran. Si se quita
antes el operador, esos recursos se quedan en `Terminating` hasta que alguien quite el finalizer a mano.

## 1 · Qué hace en DX borrar un recurso: `deletionPolicy`

| Recurso | `Retain` (por defecto) | `Delete` |
|---|---|---|
| `DXScriptApplication` | La aplicación se queda en DX | Se quita de la Script Application Library (nunca en `mode: Verify`) |
| `DXPage` | La página se queda en DX | Se borra la página |
| `DXDamCollection` | La colección y sus assets se quedan en el DAM | Se borra la colección |
| `DXTheme` | El tema se queda en DX | Se quitan su carpeta WebDAV y su registro |
| `DXDatabase` | La base de datos y su usuario se quedan en el servidor | Se borran la base de datos y el usuario (**se pierden los datos**) |

Otros recursos: borrar un `DXJavaExtension` da de baja sus portlets (si los registró él) y reinicia el Web Engine
sin la extensión; borrar un `DXXMLAccess` ejecuta su petición `cleanup`, si la tiene (se abandona a los 10
minutos). Las importaciones y exportaciones de una vez dejan en DX lo que hicieron. `DXConnection` no tiene
finalizer.

Con `Delete`, el operador necesita el **DXConnection y su Secret** para quitar el objeto de DX: borra los recursos
**antes** que el DXConnection. Un recurso cuyo borrado falla una y otra vez (evento `UndeployFailed` o
`DeleteFailed`) se reintenta; para dejarlo ir y conservar el objeto en DX, ponle `deletionPolicy: Retain`.

## 2 · Borrar tus recursos

Por namespace, con el operador todavía en marcha:

```bash
NS=dxop-samples
kubectl -n $NS delete dxjavaextensions,dxpages,dxscriptapplications,dxthemes,dxdamcollections,dxdatabases --all --wait
kubectl -n $NS delete dxxmlaccesses,dxwcmlibraryimports,dxwcmlibraryexports,dxexports,dxwcmadmintasks --all --wait
kubectl -n $NS delete dxconnections --all
kubectl -n $NS delete secret dx-admin dx-ca --ignore-not-found
```

Con Argo CD, borra la Application en cascada (lo normal) y vale lo mismo: primero los recursos, el operador sigue
en marcha.

Si el operador ya no está y un recurso se queda en `Terminating`, quítale el finalizer (entonces no se limpia nada
en DX):

```bash
kubectl -n $NS patch dxscriptapplication <nombre> --type merge -p '{"metadata":{"finalizers":null}}'
```

## 3 · Desinstalar el operador

**Helm:**

```bash
helm uninstall dxop -n dxop-system
kubectl delete namespace dxop-system
```

Quita el Deployment, el RBAC, los Services y, con `javaExtensions.enabled`, el webhook de admisión y su
certificado. Los pods del Web Engine que arranquen a partir de entonces no tienen extensiones Java.

**OLM (OperatorHub.io, OpenShift):** borra la Subscription y el ClusterServiceVersion (en OpenShift:
*Operators › Installed Operators › DX Delivery Operator › Uninstall Operator*):

```bash
kubectl -n operators delete subscription dx-delivery-operator
kubectl -n operators delete csv -l operators.coreos.com/dx-delivery-operator.operators
```

## 4 · Quitar las CRD (opcional)

Ni Helm (las CRD están en la carpeta `crds/` del chart) ni OLM borran las CRD, así que tus recursos sobreviven a
desinstalar y volver a instalar. Borrar una CRD **borra todos los recursos de ese tipo en todos los namespaces**:
hazlo solo después del paso 2.

```bash
kubectl get crd -o name | grep '\.dx\.europesip\.com$' | xargs kubectl delete
```

## Qué queda

- En DX: todo lo que tenga `deletionPolicy: Retain`, y lo que hicieron las importaciones, exportaciones y peticiones
  XMLAccess.
- En tus registros: los artefactos que subieron las exportaciones.
- En el clúster: los Secrets que escribe el operador (`outputSecretName` de `DXDatabase`, propiedad del recurso y
  borrado con él) y los ConfigMaps de salida de `DXXMLAccess` (también propiedad del recurso). Los Secrets que
  creaste tú se quedan.
