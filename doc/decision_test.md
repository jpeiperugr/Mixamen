# Elección de herramientas de test (Issue #28)

En este documento argumento la elección de las herramientas de testing para el proyecto en Go, separando los tres niveles que intervienen al probar el código: la **biblioteca de aserciones**, el **framework de tests** y el **test runner**.

Para buscar las alternativas he partido de la documentación oficial del paquete estándar de Go (https://pkg.go.dev/testing), el índice oficial de paquetes (https://pkg.go.dev) y la sección *Testing* de Awesome Go (https://github.com/avelino/awesome-go#testing), filtrando herramientas activas y compatibles con la versión de Go del proyecto.

---

## Biblioteca de aserciones

Es la herramienta encargada de comparar el resultado obtenido en el test con el resultado esperado y marcar el fallo si no coinciden.

### Criterios

1. En mi proyecto, las comprobaciones consisten en verificar si hay error o no, comprobar el mensaje de error y comparar cadenas (string) o listas ordenadas de cadenas ([]string), sin cálculos en coma flotante con margen ni estructuras complejas, por tanto la herramienta debe poder realizar estas comprobaciones.
2. Tiempo que tarda en ejecutarse, media de go test -count=1 ./... medida con hyperfine (--warmup 3 --runs 30). Uso -count=1 para evitar la caché de Go y medir el coste real de compilar y ejecutar los tests.

### Opciones evaluadas

- **Sin biblioteca externa (testing + biblioteca estándar):** comprobaciones nativas con if, strings.Contains y slices.Equal, marcando el fallo con t.Fatalf o t.Errorf.
- **testify (https://github.com/stretchr/testify):** funciones de aserción como assert.NoError, assert.ErrorContains y assert.Equal.
- **is (https://github.com/matryer/is):** biblioteca minimalista con is.NoErr e is.Equal.
- **go-cmp (https://github.com/google/go-cmp):** comparación de valores mediante cmp.Diff.
### Pruebas y resultados

Para comparar las cuatro opciones en igualdad de condiciones, he creado cuatro copias del paquete mixamen en /tmp/bench-mixamen/aserciones/. En cada copia he adaptado las aserciones de TestBuscarEjerciciosPorCriterio a su biblioteca correspondiente manteniendo exactamente los mismos casos de prueba, y he lanzado **hyperfine --warmup 3 --runs 30** ejecutando go test -count=1 ./...

![Medición de las bibliotecas de aserciones](../media/aserciones.png)

Los resultados obtenidos tras 30 ejecuciones con hyperfine son:

- **Sin biblioteca externa (testing + biblioteca estándar):** 127.2 ms ± 1.6 ms
- **is:** 128.8 ms ± 1.3 ms
- **go-cmp:** 146.9 ms ± 1.6 ms
- **testify:** 216.4 ms ± 2.1 ms

### Decisión

Viendo los resultados de la prueba no usaré bibliotecas externas ya que fue la opción más rápida (muy seguida de is).

---

## Framework de tests

Es la herramienta que organiza los test: permite agruparlos con un nombre, definir funciones auxiliares de preparación (*helpers* / *fixtures*) y controlar su ejecución.

### Criterios

1. Que permita lanzar los subtests en paralelo para verificar el principio **Independent** de F.I.R.S.T. (asegurando que ningún caso depende de otro).
2. Lo que tarda en ejecutarse, media medida con hyperfine --warmup 3 --runs 30 usando go test -count=1 ./...

### Opciones evaluadas

- **Paquete estándar testing (https://pkg.go.dev/testing):** este paquete está incluido en Go y organiza casos mediante *table-driven tests* (que son test con una tabla de entrada con su correspondiente salida esperada) con t.Run, ejecución paralela con t.Parallel() y funciones auxiliares con t.Helper().
- **Ginkgo (https://github.com/onsi/ginkgo):** framework de estilo BDD (permite escribir y automatizar test usando un lenguaje natural) con bloques BeforeEach.
- **GoConvey (https://github.com/smartystreets/goconvey):** framework de estilo BDD con bloques anidados.

### Pruebas y resultados

Para medir los tres frameworks en igualdad de condiciones, he vuelto a adaptar TestBuscarEjerciciosPorCriterio a cada opción en carpetas aisladas dentro de /tmp/bench-mixamen/: usando t.Run en el paquete estándar testing, bloques Describe/It en Ginkgo y bloques Convey anidados en GoConvey. Después he medido 30 ejecuciones con hyperfine --warmup 3 --runs 30 lanzando go test -count=1 ./...:

![Medición de los frameworks de tests](../media/frameworks.png)

Los tiempos obtenidos con hyperfine son:

- **Paquete estándar testing:** 129.1 ms ± 1.7 ms
- **GoConvey:** 143.3 ms ± 1.6 ms
- **Ginkgo:** 323.0 ms ± 4.4 ms

### Decisión

Viendo los resultados de la prueba usaré testing porque permite ejecutar los test en paralelo verificando el primer criterio y además es el más rápido.

---

## Test runner

Es la herramienta que localiza los ficheros *_test.go, compila los paquetes de test, los ejecuta e informa de qué tests pasan o fallan.

### Criterios

1. Que solo vuelva a pasar los test cuando ha cambiado el código.
2. Tiempo medio medido con hyperfine.

### Opciones evaluadas

- **go test (https://pkg.go.dev/cmd/go#hdr-Test_packages):** comando de Go.
- **Ginkgo CLI (https://github.com/onsi/ginkgo):** comando del proyecto Ginkgo.

### Pruebas y resultados

Para comprobar el primer criterio he lanzado ambas herramientas dos veces seguidas sin modificar nada: go test ./... muestra (cached) y no repite los tests hasta que modifico algún fichero, mientras que ginkgo vuelve a ejecutarlos siempre.

Pasemos con las mediciones del tiempo de ejecución con hyperfine:

![Medición de los test runners](../media/runners.png)

- **go test:** 133.5 ms ± 6.5 ms
- **Ginkgo CLI:** 137.8 ms ± 2.0 ms

### Decisión

Elijo **go test** porque cumple con el primer criterio y en las mediciones da un tiempo de ejecución ligeramente mejor.

---

## Principios F.I.R.S.T. aplicados en los tests

- **Fast:** Los test tienen que ser rápidos. Por eso todos los test que he hecho son sobre las estructuras del Catalogo.
- **Independent:** Ningún test debe depender de otro, para que si falla un test debe ser por lo que comprueba ese test y no por errores de test anteriores. Por ello en cada test creo una nueva instancia de Catalogo.
- **Repeatable:** Los test deben dar los mismos resultados, independientes de los factores externos como puedan ser: lanzarlos desde distintos ordenadores, sistemas operativos, etc. Por eso uso datos fijos definidos en las tablas de cada test.
- **Self-validating:** El propio test debe decir si se pasa correctamente o no. Esto lo hacemos comparando la salida con el resultado esperado.
- **Timely:** Los test se deben ir escribiendo a la vez que se hace la funcionalidad a tratar y no se deben dejar todos para el final. 