# Resolución de problemas

[English](troubleshooting.md) · **Español** · [README](https://github.com/europesip/dx-delivery-operator/blob/main/README.es.md)

Cada recurso cuenta lo que ha pasado en su **condición `Ready`** (estado, motivo y mensaje) y en **eventos de
Kubernetes**; los recursos de una sola vez (importaciones, exportaciones, XMLAccess, tareas de WCM) tienen además una
**`phase`**. Empieza por aquí:

```bash
kubectl -n <namespace> get dxconn,dxapp,dxp,dxdam,dxtheme,dxdb,dxjx      # columnas READY y REASON
kubectl -n <namespace> describe <tipo> <nombre>                         # condiciones, mensaje, historial, eventos
kubectl -n <namespace> get events --sort-by=.lastTimestamp
kubectl -n dxop-system logs deploy/dxop-dx-delivery-operator            # instalación con Helm
kubectl -n operators logs deploy/dx-delivery-operator                   # instalación con OLM (namespace de la Subscription)
```

`--set logLevel=debug` (Helm) da un log más detallado. Los motivos de abajo son los que pone el código; el mensaje
de la condición siempre lleva el detalle (el estado HTTP, el fichero, el error de SQL...).

## DXConnection

Todos los demás recursos esperan (`Waiting`, "DXConnection dx is not ready: …") hasta que su conexión está `Ready`.

| Motivo | Causa | Solución |
|---|---|---|
| `Connected` | Ha iniciado sesión en DX | Nada que hacer |
| `SecretError` | El Secret de `portalCredentialsSecret` (o de `tlsCASecret`) no existe, está en otro namespace o le faltan claves | Créalo en el namespace del DXConnection con las claves `username` y `password` (el de la CA: `ca.crt`) |
| `DXClientUnavailable` | "the DXClient licence has not been accepted": el operador se instaló sin aceptar la licencia de HCL DXClient | **Helm**: `helm upgrade dxop … --set dxclient.acceptLicense=true`. **OLM / OpenShift**: añade `DXCLIENT_ACCEPT_LICENSE=true` a `spec.config.env` de la Subscription (abajo). "DXClient not found": una imagen propia sin `/dxclient`, usa la imagen publicada |
| `ConfigError` | El Secret de la CA no contiene un certificado PEM | Pon el certificado (o la cadena de la CA) en formato PEM en `ca.crt` |
| `LoginFailed` | "DX is not reachable": DNS, network policy, proxy o TLS (`x509: certificate signed by unknown authority`). "DX rejected the credentials (HTTP 401)": usuario o contraseña incorrectos. "the REST login answered … and the form login failed": DX con OpenID Connect | Comprueba `url` (solo esquema y host) desde dentro del clúster; añade `tlsCASecret` con un certificado autofirmado o privado; revisa el usuario en DX. Con OIDC deja `dx.oidcCompatibility: true` (por defecto) y usa un usuario del registro de usuarios de DX |
| `InternalURLFailed` (Ready **True**) | `internalURL` no responde; las peticiones largas vuelven a `url` | Corrige o quita `internalURL` (`http://<service del web engine>.<namespace>.svc:9080`, solo si el operador corre en el mismo clúster que DX) |
| Evento `DeprecatedField` | Se usan `credentialsSecret` o `caSecret` | Cámbialos a `portalCredentialsSecret` y `tlsCASecret` |

Aceptar la licencia con OLM, en una Subscription que ya existe:

```bash
kubectl -n operators patch subscription dx-delivery-operator --type merge \
  -p '{"spec":{"config":{"env":[{"name":"DXCLIENT_ACCEPT_LICENSE","value":"true"}]}}}'
```

## Aplicaciones, páginas, DAM y temas

`DXScriptApplication`, `DXPage`, `DXDamCollection` y `DXTheme` comparten casi todos los motivos.

| Motivo | Causa | Solución |
|---|---|---|
| `Created`, `Updated`, `Restored`, `InSync`, `Verified` | Listo: subido por primera vez, subido tras un cambio, repuesto tras borrarse o editarse en DX, comprobado y sin cambios, encontrado (`mode: Verify`) | Nada que hacer |
| `Waiting` | El DXConnection no está Ready, un `dependsOn` todavía no está listo (Deployment, StatefulSet, Job, DXDamCollection, DXDatabase), o una página espera el content ID de sus aplicaciones | Lee el mensaje: dice a qué espera. Normal durante el primer minuto |
| `Suspended` | `spec.suspend: true` | Quítalo para volver a reconciliar |
| `SourceError` | No se pudo leer el origen: imagen inexistente o privada (pull secret), ConfigMap que no existe, URL inaccesible o SHA256 distinto | Revisa la referencia, `pullSecrets` (un Secret `dockerconfigjson` en el mismo namespace) y `sha256` |
| `InvalidSource` | El HTML principal (`wcm.mainHtmlFile`, por defecto `index.html`) no está en el origen, o un fichero pasa de 4,5 MB (un elemento de WCM) | Un documento HTML completo como fichero principal; divide los ficheros grandes o sírvelos desde el DAM ([limitaciones](limitations.es.md)) |
| `SubstitutionError` | Un valor de `substitutions` viene de un Secret, ConfigMap o campo que no existe | Créalo o corrige la referencia |
| `PushFailed` | DXClient no pudo subir la aplicación (tras 5 intentos) | El mensaje tiene la respuesta de DXClient; suelen ser permisos del usuario en la Script Application Library, o DX reiniciándose |
| `DXError` | Falló una llamada a la API REST de DX (búsqueda, borrado, DAM) | El mensaje tiene el estado HTTP; revisa DX y los permisos del usuario |
| `NotFound` | `mode: Verify` y la aplicación no está en DX | Esperado hasta que la traiga la sindicación; revisa `wcm.name` |
| `Drifted` | `driftPolicy: Report` y DX no coincide con el recurso | Vuelve a aplicarlo (anotación `dx.europesip.com/reconcile`) o cambia a `Restore` |
| `XMLAccessFailed` (páginas) | XMLAccess rechazó la petición | El usuario debe ser administrador de DX; el mensaje tiene el error de XMLAccess (página padre, tema o nombre único que no existe) |
| `UploadFailed` (DAM, temas) | Falló la subida de un asset o de un fichero WebDAV | Permisos en el DAM o WebDAV; tamaño del fichero; el mensaje tiene el estado HTTP |
| `RenditionPending` (DAM) | DX todavía está creando las renditions de una imagen | Nada que hacer: se vuelve a comprobar enseguida |
| `InvalidSpec`, `BaseThemeError`, `RegisterFailed` (temas) | `base.copyFiles: false` sin origen; el tema base que se copia no tiene `theme*.html`; falló el registro con XMLAccess | Corrige la spec o el tema base; mira [funciones](features.es.md) |
| Eventos `UndeployFailed`, `DeleteFailed` (y `CleanupFailed` de `DXXMLAccess`) | `deletionPolicy: Delete` no pudo quitar el objeto de DX; el recurso espera y reintenta | Corrige la causa del mensaje, o pon `deletionPolicy: Retain` para dejar ir el recurso ([Desinstalar](uninstall.es.md)) |

## DXDatabase

| Motivo | Causa | Solución |
|---|---|---|
| `Ready` | La base de datos y su propietario existen; el Secret de salida tiene los datos de conexión | Nada que hacer |
| `InvalidSpec` | Motor o nombres no válidos | Corrige la spec (el mensaje dice qué campo) |
| `SecretError` | No se pudo leer o escribir el Secret de salida (`outputSecretName`) | Comprueba que ningún otro objeto tiene un Secret con ese nombre; el operador necesita crear Secrets en ese namespace |
| `Waiting` | El Secret del administrador (`dbAdminCredentialsSecret`) no existe, o está en otro namespace que el operador no vigila | Créalo con `username` y `password`; con `dbAdminCredentialsSecretNamespace`, el operador debe vigilar también ese namespace (`watchNamespaces`) |
| `SQLError` | El servidor no responde o rechazó una sentencia | Revisa `host`/`port` y la red desde el pod del operador; el administrador debe poder crear usuarios y bases de datos (PostgreSQL: CREATEROLE + CREATEDB) |
| Evento `DropFailed` | `deletionPolicy: Delete` no pudo borrar la base de datos | Mira el mensaje; el recurso reintenta |

## DXJavaExtension

| Motivo | Causa | Solución |
|---|---|---|
| `ArtifactNotFound`, `RegistryError` | El artefacto o la etiqueta no existen, o el registro rechazó la descarga | Revisa `ref` y `pullSecrets` |
| `InvalidArtifact` | El artefacto no tiene capas WAR/JAR que el operador entienda | Constrúyelo con las anotaciones de [Extensiones Java](java-extensions.es.md) |
| `NamespaceNotEnabled` | Al namespace le falta la etiqueta `dx.europesip.com/java-extensions=enabled` | `kubectl label namespace <ns> dx.europesip.com/java-extensions=enabled` |
| `WebhookNotActive` | El pod del Web Engine se creó sin el init container | El operador se instaló sin `javaExtensions.enabled=true`, o el webhook no respondió: revisa el pod del operador y su certificado |
| `RollingOut`, `PodPending` | El Web Engine se está reiniciando con la extensión; un pod no se puede planificar | Espera; con `PodPending` revisa los recursos de los nodos |
| `RolloutFailed`, `RolledBack` | El Web Engine no estuvo listo a tiempo (`rolloutTimeout`) y se volvió a la versión anterior | Lee el log del init container y del Web Engine del pod que falló |
| `RegisterFailed` | No se pudieron registrar los portlets con XMLAccess | El mensaje tiene el error de XMLAccess |
| `DeliveryConflict`, `StartupVolumeMissing`, `StartupHookDisabled`, `StartupHookNotRun`, `SeedFailed` | Problemas de la entrega `startupHook`: los dos modos en un namespace, falta el volumen del chart de HCL, `javaExtensions.startupHook.enabled=false`, el script de arranque no se ejecutó | Mira [dos modos de entrega](java-extensions.es.md#dos-modos-de-entrega-webhook-por-defecto-o-startup-hook) |

Un pod del Web Engine que **no llega a crearse** (instalación con Helm, `failurePolicy: Fail`) significa que el
webhook no responde: el pod del operador está caído o su certificado no está listo. Arregla el operador, o pon
`javaExtensions.webhook.failurePolicy=Ignore`.

## Recursos de una sola vez: importaciones, exportaciones, XMLAccess, tareas de WCM

`DXWCMLibraryImport`, `DXWCMLibraryExport`, `DXExport`, `DXXMLAccess` y `DXWCMAdminTask` se ejecutan una vez por
cambio y muestran una `phase` (`Pending` → … → `Succeeded` o `Failed`). Con `Failed`, `kubectl describe` da el
mensaje y los eventos (`Import`, `Export`, `XMLAccess`, `WCMAdminTask`) dan cada paso. `Waiting` significa que va
antes la conexión u otra importación al mismo DX (las importaciones nunca se solapan). Vuelve a ejecutarlo cambiando
la spec o la anotación `dx.europesip.com/reconcile`. Detalles: [guía de migración](migration-guide.es.md) y
[limitaciones](limitations.es.md).

## Pedir ayuda

Abre una issue con el formulario *Question / feedback* o *Bug*, e incluye la plataforma y las versiones,
`kubectl get <tipo> <nombre> -o yaml` (el estado) y el log del operador, **sin credenciales**.
