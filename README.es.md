# DX Delivery Operator

[![CI](https://github.com/europesip/dx-delivery-operator/actions/workflows/ci.yml/badge.svg)](https://github.com/europesip/dx-delivery-operator/actions/workflows/ci.yml)
[![Versión](https://img.shields.io/github/v/release/europesip/dx-delivery-operator)](CHANGELOG.es.md)
[![Licencia: MIT](https://img.shields.io/badge/licencia-MIT-blue)](LICENSE)
[![Artifact Hub](https://img.shields.io/endpoint?url=https://artifacthub.io/badge/repository/dx-delivery-operator)](https://artifacthub.io/packages/helm/dx-delivery-operator/dx-delivery-operator)
[![OperatorHub.io](https://img.shields.io/badge/OperatorHub.io-dx--delivery--operator-blue)](https://operatorhub.io/operator/dx-delivery-operator)

[English](README.md) · [Documentación](docs/index.es.md) · [Historial de versiones](CHANGELOG.es.md) · [Hoja de ruta](https://github.com/orgs/europesip/projects/3)

**Entrega aplicaciones y contenido de HCL DX desde Git, al estilo de Kubernetes.** Declaras en YAML una Script
Application, sus páginas, sus ficheros del DAM, su base de datos, un tema o un portlet Java; el operador los pone en
DX, informa de su estado en Kubernetes y los vuelve a dejar como estaban cuando alguien los cambia o los borra en DX.
También lleva librerías WCM, páginas y paquetes de portal completos entre portales como artefactos OCI.

| | |
|---|---|
| **Para quién** | Equipos que tienen HCL DX Compose (o DX Core) en Kubernetes y entregan sus propias aplicaciones y contenido |
| **El problema** | Los push de DXClient son pasos sueltos e imperativos: nada en Kubernetes sabe qué hay en DX, cada cambio repite todo, páginas, DAM y bases de datos necesitan scripts, y lo que se cambia a mano en DX pasa desapercibido |
| **Qué hace** | Convierte cada pieza en un **recurso con un estado deseado y un status**, que se reconcilia continuamente con DX |
| **Qué aporta** | GitOps para DX (Argo CD muestra la salud), la misma compilación en todos los entornos, detección y corrección de cambios, borrados seguros, contenido entre portales en un formato estándar |

No es un producto de HCL. Probado en HCL DX Compose CF239 sobre k3s (Kubernetes 1.35).

![kubectl con las aplicaciones, páginas y tema de una intranet, todo sincronizado](docs/images/kubectl-get.png)

## Cómo encaja

```mermaid
flowchart LR
  git["Git / Argo CD<br/>recursos YAML"] --> k8s
  subgraph k8s["Kubernetes"]
    res["DXScriptApplication · DXPage · DXDamCollection<br/>DXTheme · DXDatabase · DXJavaExtension<br/>DXWCMLibraryImport/Export · DXExport · DXXMLAccess"]
    op["DX Delivery Operator<br/>controladores · DXClient · webhook de admisión"]
    res -- "estado deseado" --> op
    op -- "status · eventos" --> res
  end
  reg[("Registro OCI<br/>imágenes · artefactos")]
  db[("PostgreSQL · Oracle<br/>SQL Server")]
  subgraph dx["HCL DX"]
    wcm["WCM · páginas (XMLAccess)<br/>DAM · temas (WebDAV)"]
    we["Pod del Web Engine<br/>(imagen oficial)"]
  end
  reg -- "fuentes, exportaciones, extensiones Java" --- op
  op -- "push · comprobación · restauración" --> wcm
  op -- "init container" --> we
  op -- "base de datos + Secret" --> db
```

## Funciones

| Área | Recursos | Qué obtienes |
|---|---|---|
| **Entregar aplicaciones** | `DXScriptApplication`, `DXPage`, `DXDamCollection`, `DXTheme`, `DXDatabase` | Una Script Application desde una imagen OCI, un ConfigMap o una URL, con `substitutions` por entorno; sus páginas, ficheros del DAM (URL estables), tema y base de datos del backend. Se sube solo si algo cambió; se restaura si se borra o se edita en DX |
| **Llevar contenido entre portales** | `DXWCMLibraryExport`, `DXWCMLibraryImport`, `DXExport`, `DXXMLAccess` | Librerías WCM, la Portal Site, páginas y XMLAccess como artefactos OCI en tu registro, con simulación previa, lotes automáticos y portales virtuales; desde y hacia DX Compose, DX Core y el DX tradicional sobre WebSphere |
| **Java propio en DX Compose** | `DXJavaExtension` | Portlets JSR 168/286 y JAR de librería compartida cargados sobre la imagen **oficial** del Web Engine (sin imagen propia), desplegados pod a pod con vuelta atrás y portlets registrados solos. Ejecutar Java propio en DX Compose exige que el cliente tenga derecho al **Java Transition Module** (JTM) de HCL |
| **Mantenimiento de WCM** | `DXWCMAdminTask` | El *member fixer* y el *workflow checker*, en modo informe salvo que pidas corregir |
| **Todos los recursos** | | `dependsOn` (primero el backend), política de cambios (`Restore` / `Report`), política de borrado (`Retain` / `Delete`), `suspend`, condiciones, eventos de Kubernetes, health checks de Argo CD |

Cada recurso en detalle: [Funciones](docs/features.es.md) · cada campo: [referencia de la API](docs/reference.md).

## Inicio rápido

Un primer resultado en unos 10 minutos, con el [ejemplo 01](samples/01-hello/hello.yaml) (un fichero HTML en
un ConfigMap y una página: sin registro, sin compilar imágenes, sin base de datos). El recorrido completo, con la
instalación por OLM y qué hacer cuando falla un paso: [Primeros pasos](docs/getting-started.es.md).

Requisitos: HCL DX Compose (probado con CF239) accesible por HTTPS desde el clúster, un usuario administrador de DX,
Kubernetes 1.27 o posterior (probado con 1.35), Helm 3.8 o posterior. **Sin login en ningún registro**: el chart y
las imágenes son públicos.

1. **Instalar.** La imagen del operador incluye HCL DXClient, software de HCL con su propia licencia
   ([LICENSE-DXClient.md](LICENSE-DXClient.md)): léela (`docker run --rm hclcr.io/dx-public/dxclient:v95_CF239_20261103-1404 /dxclient/bin/dxclient accept-license`) y acéptala.
   Con OLM (OperatorHub.io, OpenShift) la licencia se acepta en la Subscription
   ([más abajo](#instalar-desde-un-catálogo-operatorhubio-o-artifact-hub)).

   ```bash
   helm upgrade --install dxop oci://ghcr.io/europesip/charts/dx-delivery-operator --version 0.17.1 \
     -n dxop-system --create-namespace --set dxclient.acceptLicense=true
   ```

2. **Conectar con DX.** Crea el namespace y el Secret con el usuario de DX, y aplica
   [samples/00-connection.yaml](samples/00-connection.yaml) con `url` apuntando a tu DX
   (`https://dx.example.com`: solo esquema y host). Solo con un certificado autofirmado o privado, crea también un
   Secret `dx-ca` con la clave `ca.crt` y descomenta `tlsCASecret` en ese fichero.

   ```bash
   kubectl create namespace dxop-samples
   kubectl -n dxop-samples create secret generic dx-admin --from-literal=username='<administrador de DX>' --from-literal=password='<contraseña>'
   curl -sLO https://raw.githubusercontent.com/europesip/dx-delivery-operator/main/samples/00-connection.yaml
   # edita url y después:
   kubectl -n dxop-samples apply -f 00-connection.yaml
   kubectl -n dxop-samples get dxconnection dx -o wide       # READY True: "signed in to https://dx.example.com as ..."
   ```

3. **Entregar la aplicación hello y su página:**

   ```bash
   kubectl -n dxop-samples apply -f https://raw.githubusercontent.com/europesip/dx-delivery-operator/main/samples/01-hello/hello.yaml
   kubectl -n dxop-samples get dxscriptapplications,dxpages
   ```

   En alrededor de un minuto las dos están `READY True` con el motivo `Created`; `kubectl -n dxop-samples get dxpage
   dxop-hello -o wide` muestra la URL de la página en DX.

4. **Si algo no está Ready**, el motivo y el mensaje dicen por qué:

   ```bash
   kubectl -n dxop-samples describe dxscriptapplication dxop-hello
   kubectl -n dxop-samples get events --sort-by=.lastTimestamp
   kubectl -n dxop-system logs deploy/dxop-dx-delivery-operator
   ```

   Cada motivo y su solución: [Resolución de problemas](docs/troubleshooting.es.md).

Una aplicación real suele venir de una imagen de tu propio registro, llamar a un backend y esperarlo (`dependsOn`):
mira el [ejemplo real](docs/getting-started.es.md#un-ejemplo-real-ilustrativo) (ilustrativo) y los ejemplos
[02](samples/02-image/hello-dx.yaml) y [04](samples/04-backend-db/visits.yaml).

Valores del chart: [values.yaml](charts/dx-delivery-operator/values.yaml) (por ejemplo `watchNamespaces`). Guías
paso a paso: [Migrar un portal](docs/migration-guide.es.md) · [Extensiones Java](docs/java-extensions.es.md) ·
[DX Core](docs/dx-core.es.md).

## Instalar desde un catálogo: OperatorHub.io o Artifact Hub

El mismo operador está publicado en dos catálogos públicos. Usa el que encaje con cómo gestionas tu clúster; el
comando de Helm del inicio rápido sigue funcionando igual.

| | [OperatorHub.io](https://operatorhub.io/operator/dx-delivery-operator) (OLM) | [Artifact Hub](https://artifacthub.io/packages/helm/dx-delivery-operator/dx-delivery-operator) (chart de Helm) |
|---|---|---|
| **Qué instalas** | El bundle de OLM, con una `Subscription` | El chart de Helm `oci://ghcr.io/europesip/charts/dx-delivery-operator` |
| **Actualizaciones** | **Automáticas** desde el canal `alpha` (o con aprobación manual: `installPlanApproval: Manual`) | Cuando tú decides: `helm upgrade --version …`; Artifact Hub te avisa por correo de cada versión nueva |
| **CRD y RBAC** | Los instala y actualiza OLM | Los instala el chart |
| **Ideal para** | Clústeres que ya usan OLM, y OpenShift (donde OperatorHub está integrado en la consola) | Usuarios de Helm y Argo CD; equipos que quieren ver los valores, las CRD y las imágenes antes de instalar |
| **Además** | Una forma estándar de instalar y actualizar todos tus operadores | Publicador verificado, informe de seguridad de las imágenes, referencia de valores y CRD, historial de versiones |

**Desde OperatorHub.io.** En un clúster con OLM (OperatorHub.io da los comandos para instalarlo), crea la
Subscription; la licencia de HCL DXClient se acepta aquí (ver el paso 1 del inicio rápido):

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

**Desde Artifact Hub.** Abre la página del paquete, pulsa *Install* y copia el comando: es el mismo chart del inicio
rápido, publicado por el publicador verificado EUROPESIP. Pulsa *Subscribe* (la campana) para recibir aviso de las versiones nuevas.

**Desde la consola de OpenShift.** El operador está en el catálogo comunitario de OpenShift (el OperatorHub de la
consola de OpenShift): busca *DX Delivery Operator*, instálalo y acepta la licencia de DXClient en la Subscription.
Pasos: [OpenShift y otras plataformas](docs/openshift.es.md#instalar-desde-la-consola-de-openshift).

## Verlo funcionar

| | |
|---|---|
| ![kubectl describe: condiciones e historial de una Script Application](docs/images/kubectl-describe.png) | **Un status fiable.** Las condiciones dicen si las dependencias están listas, si DX coincide con el recurso y el content ID en DX. El historial guarda cada push: `Created`, `Updated` y `Restored` (alguien la borró o la editó en DX y el operador la volvió a dejar) |
| ![kubectl: exportaciones e importaciones de librerías WCM y paquetes portables](docs/images/kubectl-transfer.png) | **Contenido entre portales.** Exportaciones de librerías WCM a artefactos OCI, importaciones con simulación previa (`DryRun`) y avisos, y paquetes portables, todo como recursos de una sola vez |
| ![Los ejemplos 03, 05 y 01 en la página del ejemplo 08](docs/images/showcase.png) | **En el portal.** Tres Script Applications de ejemplo en una página creada por el operador: una imagen del DAM, una aplicación con carpetas de ficheros y otra desde un ConfigMap |

Vídeos (en inglés, con subtítulos EN/ES):

| Vídeo | Qué se ve |
|---|---|
| [DX Delivery Operator: Your Whole Portal, Declared in Git](https://youtu.be/JEFRzCmjCtw) | El operador en pocos minutos: aplicaciones, páginas, DAM y temas declarados en Git |
| [DX Delivery Operator: the Complete Tour](https://youtu.be/mY2rUPd9cSU) (9:27) | Todos los recursos, la corrección de cambios en DX, importaciones y exportaciones entre portales |
| [Java Portlets on HCL DX Compose Without a Custom Image](https://youtu.be/bvTHifIU8nA) (8:23) | `DXJavaExtension`: un portlet JSR 286 cargado desde un registro sobre la imagen oficial |
| [Lucía's First Day: HCL DX Compose, Truly Integrated with Your Architecture](https://youtu.be/Aj6zETHoi4k) (9:00) | La historia de una desarrolladora: de Backstage a una aplicación entregada por el operador |

## Ejemplos

Aplicaciones pequeñas, cada una para un caso. Se aplican en un namespace con el Secret de DX y
[00-connection.yaml](samples/00-connection.yaml). `kubectl apply -k samples/` aplica los que no necesitan nada más
(01, 02, 03, 05, 06, 08, 09); los demás indican sus requisitos en
[samples/kustomization.yaml](samples/kustomization.yaml):

| Ejemplo | Qué muestra |
|---|---|
| [01-hello](samples/01-hello/hello.yaml) | La más pequeña: un HTML en un ConfigMap, sustituciones y una página |
| [02-image](samples/02-image/hello-dx.yaml) | Una aplicación React real ([Hello DX](https://github.com/europesip/hcl-dx-scriptapp-helm)) desde una imagen |
| [03-dam](samples/03-dam/dam.yaml) | Un logo en el DAM (público) y su URL en la aplicación, que espera a la colección |
| [04-backend-db](samples/04-backend-db/visits.yaml) | Un backend ([Go](samples/04-backend-db/visits-api)) con su propia base de datos PostgreSQL, publicado en el host de DX; la aplicación lo espera |
| [05-bundle-image](samples/05-bundle-image) | Una imagen con varios ficheros en carpetas (HTML, CSS, JS): la misma compilación para todos los entornos |
| [06-url](samples/06-url/url.yaml) | Una aplicación desde una URL `.tar.gz` (un tag de GitHub), con su SHA256 |
| [07-verify](samples/07-verify/verify.yaml) | `mode: Verify`: solo comprueba que la aplicación está en DX (entornos con sindicación) |
| [08-page](samples/08-page/page.yaml) | Una página con tres aplicaciones, una posición y una política de borrado |
| [09-theme](samples/09-theme/theme.yaml) | Un tema propio (el [tema de ejemplo de EUROPESIP](https://github.com/europesip/hcl-dx-theme-sample), desde su release) y una página que lo usa |
| [10-wcm-library-import](samples/10-wcm-library-import/wcm-library-import.yaml) | Importar en un portal virtual las librerías WCM de un export de ConfigEngine, después de una simulación |
| [11-xmlaccess](samples/11-xmlaccess/xmlaccess.yaml) | Peticiones XMLAccess propias, en línea o desde Git |
| [12-wcm-library-export](samples/12-wcm-library-export/wcm-library-export.yaml) | Exportar librerías WCM a un artefacto OCI en un registro |
| [13-dx-export](samples/13-dx-export/dx-export.yaml) | Un paquete portable: páginas, Portal Site y librerías WCM en un artefacto |
| [14-wcm-admin-task](samples/14-wcm-admin-task/wcm-admin-task.yaml) | El *member fixer* y el *workflow checker* de WCM, en modo informe |
| [15-dx-core](samples/15-dx-core/dx-core.yaml) | DX Core (DX tradicional sobre WebSphere): su conexión, la exportación de un sitio con su tema y su importación en otro portal |
| [16-java-portlet](samples/16-java-portlet) | Un portlet JSR 286 (EUROPESIP Showcase, público en ghcr.io) desde un registro sobre la imagen oficial del Web Engine, en su propia página (`DXJavaExtension`) |

## GitOps con Argo CD

Los recursos son objetos de Kubernetes normales: van en Git y una Application de Argo CD apunta a ellos. Argo CD los
aplica; el operador hace el trabajo en DX y lo refleja en el status. Con los health checks de
[examples/argocd](examples/argocd), Argo CD los muestra como Progressing, Healthy o Degraded. Publicar una versión
nueva de una aplicación es un commit que cambia la etiqueta (o el digest) de su imagen.

## Por qué un operador y no un Job de Helm

| | Chart de Helm con un Job de DXClient | Operador |
|---|---|---|
| Subir la aplicación | En cada install/upgrade, siempre | **Solo si algo cambió** (hash de ficheros y ajustes) |
| Saber si está en DX | No (log de un Job terminado) | **Sí**: status, condiciones, eventos, `kubectl get` |
| Borrada o editada en DX, DX reinstalado | Pasa desapercibido | **Se detecta y se restaura** en la siguiente comprobación |
| Páginas, DAM, base de datos | Scripts propios por aplicación | **Recursos declarativos**, reutilizables |
| La misma compilación en todos los entornos | Valores metidos en la compilación o en el chart | `substitutions` por entorno |
| Orden (primero el backend) | Pesos de los hooks | `dependsOn`, esperas y reintentos |
| Quitar de DX al desinstalar | A mano | `deletionPolicy: Delete` |
| GitOps (Argo CD) | Los hooks se repiten en cada sync, sin salud | Recursos normales con **salud** |
| Push simultáneos a un DX | Los Jobs pueden chocar | **Serializados** por el operador |

El chart de Helm sigue siendo buena opción para una sola aplicación que se instala una vez. La historia del
operador: [Por qué un operador](docs/why.es.md).

## Plataformas

| | |
|---|---|
| **DX** | DX Compose (por defecto, probado en CF239); [DX Core](docs/dx-core.es.md) (`runtime: core`); el DX tradicional sobre WebSphere como origen o destino de exportaciones e importaciones |
| **Kubernetes** | 1.27 o posterior (el mínimo del bundle de OLM); probado en k3s con Kubernetes 1.35. El mismo chart funciona en **OpenShift** (`restricted-v2`, sin UID fijo, service CA de OpenShift) sin valores extra, pero **todavía no se ha probado en OpenShift**: [OpenShift y otras plataformas](docs/openshift.es.md) |
| **Instalación** | Chart de Helm `oci://ghcr.io/europesip/charts/dx-delivery-operator`; el bundle de OLM que se genera a partir de él (`make bundle`) está publicado en [OperatorHub.io](https://operatorhub.io/operator/dx-delivery-operator) y el chart en [Artifact Hub](https://artifacthub.io/packages/helm/dx-delivery-operator/dx-delivery-operator) ([cuál usar](#instalar-desde-un-catálogo-operatorhubio-o-artifact-hub)) y en el catálogo comunitario de OpenShift ([detalles](docs/openshift.es.md#operatorhub-bundle-de-olm)) |
| **Bases de datos** (`DXDatabase`) | PostgreSQL, Oracle, SQL Server (servidores existentes) |

## Documentación

| | |
|---|---|
| [Primeros pasos](docs/getting-started.es.md) | Instalar, conectar y entregar una primera aplicación en unos 10 minutos |
| [Funciones](docs/features.es.md) | Cada recurso y lo que el operador hace con él |
| [Cómo funciona](docs/how-it-works.es.md) | Las piezas, el bucle de reconciliación de cada recurso, concurrencia, status y eventos |
| [Guía: migrar un portal, XMLAccess](docs/migration-guide.es.md) | Librerías, Portal Site, páginas, temas y peticiones XMLAccess |
| [Paquetes portables](docs/portable-bundles.es.md) · [Atributos de los artefactos](docs/artifact-annotations.es.md) | El formato de `DXExport` y las anotaciones de cada artefacto |
| [Extensiones Java](docs/java-extensions.es.md) | `DXJavaExtension`: Java propio sobre la imagen oficial del Web Engine |
| [Módulos de mantenimiento de WCM](docs/wcm-admin-tasks.es.md) · [DX Core](docs/dx-core.es.md) · [OpenShift](docs/openshift.es.md) | Casos concretos |
| [Restricciones y limitaciones](docs/limitations.es.md) · [Campos de Secrets](docs/secret-fields.es.md) | Lo que DX permite; de quién es cada credencial |
| [Resolución de problemas](docs/troubleshooting.es.md) · [Desinstalar y limpiar](docs/uninstall.es.md) | Cada motivo de estado y su solución; quitar los recursos, el operador y las CRD |
| [Referencia de la API](docs/reference.md) | Cada campo de cada recurso, generada a partir de los CRD |
| [Cómo trabajamos](docs/workflow.es.md) | Issues, el tablero del proyecto y las especificaciones |

Las mismas páginas se publican como TechDocs en Backstage (`mkdocs.yml`).

## Restricciones y limitaciones

Las importantes (todas en [docs/limitations.es.md](docs/limitations.es.md)):

- **El HTML principal debe ser un documento completo** (`<html><head>…</head><body>…</body></html>`): DXClient
  conserva los `<link>` y `<script>` del `<head>` y el contenido del `<body>`.
- **Cada fichero tiene un límite de 4,5 MB** (un elemento de WCM); el operador rechaza los mayores antes de tocar DX.
- **Las páginas anónimas** necesitan que los usuarios anónimos tengan el rol User en la Script Application Library.
- Una Script Application restaurada tras **borrarse** en DX recibe un **content ID nuevo**; sus páginas se
  reconstruyen.
- Cambiar la **lista de aplicaciones de una página** la vuelve a crear.
- **Push o sindicación, por entorno**: donde el contenido llega por sindicación, `mode: Verify`.
- Los cambios hechos en DX a objetos gestionados **se sobrescriben** (`driftPolicy: Restore`); usa `Report` donde se
  edite en DX.
- **Importación de librerías WCM**: subidas de como máximo 500 MB, nombres de fichero sin espacios, peticiones de 20
  minutos (se resuelve con lotes); Portal Site nunca se importa salvo que se pida.

## Desinstalar y limpiar

Borra tus recursos **antes** que el operador: las Script Applications, páginas, colecciones de DAM, temas, bases de
datos, extensiones Java y recursos XMLAccess llevan un finalizer y, sin el operador, se quedan en `Terminating`.
`deletionPolicy` decide qué pasa en DX: `Retain` (por defecto) deja el objeto en DX, `Delete` lo quita (y borra la
base de datos de un `DXDatabase`); necesita el DXConnection, así que borra el DXConnection el último.

```bash
kubectl -n dxop-samples delete dxjavaextensions,dxpages,dxscriptapplications,dxthemes,dxdamcollections,dxdatabases,dxxmlaccesses --all --wait
kubectl -n dxop-samples delete dxconnections --all
helm uninstall dxop -n dxop-system          # OLM: borra la Subscription y el CSV
kubectl get crd -o name | grep '\.dx\.europesip\.com$' | xargs kubectl delete   # opcional: borra todos los recursos de estos tipos
```

Ni Helm ni OLM borran nunca las CRD. Detalles, finalizers atascados y OLM: [Desinstalar y limpiar](docs/uninstall.es.md).

## Resolución de problemas

Cada recurso muestra una condición `Ready` con un **motivo** (columna `REASON` de `kubectl get`) y un mensaje, además
de eventos. Los más habituales:

| Motivo | Causa | Solución |
|---|---|---|
| `DXClientUnavailable` (DXConnection) | No se aceptó la licencia de HCL DXClient | Helm: `--set dxclient.acceptLicense=true`. OLM/OpenShift: `DXCLIENT_ACCEPT_LICENSE=true` en `spec.config.env` de la Subscription |
| `SecretError` (DXConnection) | Falta el Secret de credenciales o de la CA, o le faltan claves | `username` y `password` (CA: `ca.crt`) en el namespace del DXConnection |
| `LoginFailed` (DXConnection) | DX no accesible, certificado no reconocido o credenciales incorrectas | Comprueba `url` desde el clúster; añade `tlsCASecret`; revisa el usuario |
| `Waiting` | El DXConnection o un `dependsOn` todavía no están listos | Lee el mensaje; normal durante el primer minuto |
| `SourceError`, `InvalidSource` | Imagen, ConfigMap o URL ilegibles; sin HTML principal o un fichero de más de 4,5 MB | Corrige el origen o sus `pullSecrets` |
| `PushFailed`, `DXError`, `XMLAccessFailed` | DX rechazó la subida, una llamada REST o una petición XMLAccess | El mensaje tiene la respuesta de DX; suelen ser los permisos del usuario de DX |

Todos los motivos de cada recurso: [Resolución de problemas](docs/troubleshooting.es.md).

## Seguridad

- Las credenciales de DX están en Secrets. DXClient las recibe en su fichero de configuración durante cada push
  (nunca en la línea de comandos) y el fichero se borra después; las contraseñas se ocultan en los logs.
- El operador corre como usuario no root y sin privilegios, y necesita un usuario de DX con los permisos de lo que
  declares.
- Los valores de `substitutions` acaban en ficheros que cualquier visitante puede descargar: nunca pongas
  credenciales ahí.

**El RBAC es de todo el clúster.** El chart de Helm vincula un **ClusterRole** al operador, y el bundle de OLM pide
las mismas reglas como `clusterPermissions`. `watchNamespaces` (Helm) o el OperatorGroup (OLM) limitan los
namespaces que el operador **vigila y guarda en caché**, no lo que su ServiceAccount puede hacer: las reglas de
abajo valen en todos los namespaces. Todavía no hay RBAC por namespace. Las reglas sensibles y para qué sirven:

| Regla | Para qué sirve |
|---|---|
| Secrets: get, list, watch | Leer las credenciales de DX (`portalCredentialsSecret`), la CA (`tlsCASecret`), el administrador de base de datos de `DXDatabase`, los pull secrets y las `substitutions` que vienen de Secrets |
| Secrets: create, update, patch | Escribir el Secret de salida de `DXDatabase` (datos de conexión para el backend) y la clave del startup hook de las extensiones Java (`<release>-startup-hook`) |
| ConfigMaps: create, update, patch | Guardar las respuestas de DX de `DXXMLAccess` y los informes de `DXWCMAdminTask` |
| StatefulSets: patch | `DXJavaExtension`: reiniciar el Web Engine cuando cambia una extensión (una anotación en su plantilla de pod) |
| Pods, PersistentVolumeClaims: patch | `DXJavaExtension` con entrega `startupHook`: marcar los pods del Web Engine servidos y el volumen de arranque preparado |
| Jobs: create, delete | `DXJavaExtension` con entrega `startupHook`: un Job corto escribe el script de arranque en el volumen del chart de HCL |
| Namespaces, MutatingWebhookConfigurations, EndpointSlices: lectura | `DXJavaExtension`: comprobar la etiqueta del namespace y que el webhook está registrado y responde |
| Deployments, StatefulSets, Jobs: lectura | `dependsOn`: esperar al backend antes de subir |

Con `javaExtensions.enabled=true` (Helm; el bundle de OLM lo registra siempre, con `failurePolicy: Ignore`) un
**webhook de admisión mutante** añade el init container que copia las extensiones a los pods del Web Engine, solo
en los namespaces con la etiqueta `dx.europesip.com/java-extensions=enabled`.

Las vulnerabilidades se comunican en privado: [SECURITY.md](SECURITY.md).

## Desarrollo

```bash
make manifests generate && ./hack/sync-chart.sh   # tras cambiar api/
go test ./internal/...
make install                                      # los CRD en el clúster actual
DXCLIENT_HOME=<carpeta de dxclient> DXCLIENT_ACCEPT_LICENSE=true go run ./cmd --leader-elect=false
make bundle                                       # el bundle de OLM, a partir del chart
```

Para ejecutarlo fuera de un contenedor, extrae `/dxclient` de la imagen de DXClient (`crane export ... | tar -x
dxclient`) y usa Node.js 24. Cambió de nombre en la 0.13.0 (hasta la 0.12.x era *HCL DX Script Application operator*;
la API es la misma): [actualizar desde la 0.12.x](CHANGELOG.es.md#0130--2026-11-23).

## Licencia

MIT ([LICENSE](LICENSE)) para este repositorio. La imagen del operador contiene HCL DXClient con la licencia de HCL
([LICENSE-DXClient.md](LICENSE-DXClient.md)). HCL, HCL Digital Experience y DXClient son marcas de HCL Technologies
Ltd. Hecho por [EUROPESIP](https://www.europesip.com).

**Atribución:** cualquier copia o redistribución de este código, modificado o no (también si se rehace con herramientas de IA), debe mantener el aviso de copyright (`Copyright (c) 2026 EUROPESIP`) y el texto de la licencia MIT.
