# Elección de la imagen base para el contenedor de pruebas

## Criterios de búsqueda

Para obtener las imágenes candidatas en Docker Hub se aplicaron estos filtros previos:

- Las imágenes deben ser del catálogo oficial de imágenes de docker.
- Deben ser o bien un sistema operativo base (para instalar Go manualmente) o bien imágenes oficiales de Go.
- Deben ser las últimas versiones estables de la imagen.

## Requisitos del contenedor

- Ejecutar la última versión estable de Go (1.27)
- Instalar y ejecutar make test
- Ejecutarse con un usuario de sistema no privilegiado

## Criterios de elección

1. Tamaño de la imagen una vez desplegada tras construir la imagen final con Go, make y el usuario mixamen (docker images).
2. Menor número de paquetes instalados.

En caso de que una imagen gane en tamaño y otra en nº de paquetes tendrá más peso el tamaño.

## Cómo lo he comprobado

Última versión estable de Go:

```bash
date +%Y-%m-%d
curl -fsSL 'https://go.dev/VERSION?m=text' | head -n1
```

Tamaño de las imágenes (docker images):

```bash
docker images --format "table {{.Repository}}:{{.Tag}}\t{{.Size}}"
```

Versión de Go disponible y número de paquetes en cada imagen base:

```bash
docker run --rm golang:latest go version
docker run --rm golang:alpine go version
docker run --rm debian:stable-slim sh -c "apt-get update -qq && apt-cache policy golang-go | head -n 3"
docker run --rm ubuntu:latest sh -c "apt-get update -qq && apt-cache policy golang-go | head -n 3"
docker run --rm alpine:latest sh -c "apk update -q && apk search -xe go"

docker run --rm golang:latest sh -c "dpkg-query -f '.\n' -W | wc -l"
docker run --rm golang:alpine sh -c "apk info | wc -l"
docker run --rm debian:stable-slim sh -c "dpkg-query -f '.\n' -W | wc -l"
docker run --rm ubuntu:latest sh -c "dpkg-query -f '.\n' -W | wc -l"
docker run --rm alpine:latest sh -c "apk info | wc -l"
```

Verificación de las imágenes construidas (usuario no privilegiado, ejecución de tests y conteo final de paquetes):

```bash
docker run --rm <imagen> id
docker run --rm <imagen> sh -c "(apk info 2>/dev/null || dpkg-query -f '.\n' -W) | wc -l"
docker run --rm -u 1001 -t -v "$(pwd):/app/test:ro" <imagen>
```

En el último comando, -u 1001 ejecuta make test con un UID externo distinto de root (y del propio usuario mixamen creado en la imagen), y :ro monta el directorio del proyecto en solo lectura para comprobar que los tests no necesitan escribir en él.

## Imágenes base candidatas

### golang:latest

- **Versión de Go:** go1.27.5 (preinstalado)
- **Tamaño base (docker images):** 1.34 GB
- **Paquetes base:** 206
- **Pasa a prueba:** No, porque parte ya de 1.34 GB y 206 paquetes, muy por encima de las demás opciones.

### ubuntu:latest

- **Versión de Go:** 2:1.26~1 (inferior a la 1.27)
- **Tamaño base (docker images):** 163 MB
- **Paquetes base:** 87
- **Pasa a prueba:** No, porque no alcanza go 1.27 con apt, así que obligaría a instalar el mismo binario oficial go1.27.5 que en debian:stable-slim, partiendo de una base 44 MB más pesada y con 9 paquetes más.

### debian:stable-slim

- **Versión de Go:** 2:1.24~2 (inferior a la 1.27)
- **Tamaño base (docker images):** 119 MB
- **Paquetes base:** 78
- **Pasa a prueba:** Sí, tampoco alcanza la versión 1.27 con apt pero podemos probar a instalar el binario oficial y ver si es mejor que el resto de opciones.

### alpine:latest

- **Versión de Go:** go-1.27.5-r0 (apk)
- **Tamaño base (docker images):** 13.1 MB
- **Paquetes base:** 16
- **Pasa a prueba:** Sí, apk puede alcanzar la versión 1.27 y por ahora es la imagen de menor tamaño y menos paquetes.

### golang:alpine

- **Versión de Go:** go1.27.5 (preinstalado)
- **Tamaño base (docker images):** 382 MB
- **Paquetes base:** 17
- **Pasa a prueba:** Sí, viene con go ya instalado y ocupa menos y con menos paquetes que golang:latest.

## Imágenes construidas y probadas

Las tres finalistas se construyeron con --no-cache en commits independientes dentro de la rama Objetivo-5:

### jpeiper/mixamen:prueba-alpine (base: alpine:latest)

- **Tamaño final (docker images):** 563 MB
- **Paquetes finales:** 32
- **Tests (-u 1001, :ro):** PASS (0.018s)

### jpeiper/mixamen:prueba-debian (base: debian:stable-slim)

- **Tamaño final (docker images):** 486 MB
- **Paquetes finales:** 79
- **Tests (-u 1001, :ro):** PASS (0.015s)

### jpeiper/mixamen:prueba-golang-alpine (base: golang:alpine)

- **Tamaño final (docker images):** 383 MB
- **Paquetes finales:** 18
- **Tests (-u 1001, :ro):** PASS (0.015s)

## Decisión final: golang:alpine

Elijo golang:alpine como imagen base definitiva porque es la mejor en los dos criterios: 383 MB y 18 paquetes.

- Por qué Alpine/musl es válido en este proyecto: los problemas habituales de Alpine/musl afectan sobre todo a binarios dependientes de glibc, uso de CGO o ejecuciones con -race. Mixamen usa únicamente la biblioteca estándar de Go y make test ejecuta go test -v ./... por lo que no se ve afectado. Si en el futuro hiciera falta CGO, -race o aparecieran fallos específicos de musl, la alternativa ya validada sería debian:stable-slim.