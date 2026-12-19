# Elección de herramientas de test

Todas las comparativas se realizaron en módulos de Go independientes y temporales (un go.mod aislado por opción, eliminados tras obtener las mediciones).

## Criterios de búsqueda

- Compatibles con la versión de Go del proyecto (go 1.27).
- Fuentes revisadas (pkg.go.dev, Awesome Go, etc.).

## Test runner

### Criterios

1. Que solo vuelva a pasar los tests cuando ha cambiado el código.
2. Tiempo medio medido con hyperfine.

### Opciones evaluadas

- go test (https://pkg.go.dev/cmd/go#hdr-Test_packages).
- Ginkgo CLI (https://github.com/onsi/ginkgo).

### Pruebas y resultados

Para comprobar el primer criterio he lanzado ambas herramientas dos veces seguidas sin modificar nada: go test ./... muestra (cached) y no repite los tests hasta que modifico algún fichero, mientras que ginkgo vuelve a ejecutarlos siempre.

Pasemos con las mediciones del tiempo de ejecución con hyperfine:

![Medición de los test runners](../media/runners.png)

- **go test:** 131.4 ms ± 2.1 ms
- **Ginkgo CLI:** 141.0 ms ± 2.1 ms

### Decisión

Elijo **go test** porque es un poco más rápido y principalmente porque Ginkgo CLI no cumple con el primer criterio y go test sí.

---

## Framework de tests

### Criterios

1. Lo que tarda en ejecutarse con el test runner elegido, media medida con hyperfine
### Opciones evaluadas

- testing (https://pkg.go.dev/testing)
- Ginkgo (https://github.com/onsi/ginkgo)
- GoConvey (https://github.com/smartystreets/goconvey)

### Pruebas y resultados

Para medir los tres frameworks en igualdad de condiciones, he vuelto a adaptar CatalogarEjercicio a cada opción en carpetas aisladas. Después he medido 50 ejecuciones con hyperfine:

![Medición de los frameworks de tests](../media/frameworks.png)

Los tiempos obtenidos con hyperfine son:

- **testing:** 131.8 ms ± 2.1 ms
- **GoConvey:** 145.1 ms ± 1.7 ms
- **Ginkgo:** 344.9 ms ± 5.7 ms

### Decisión

Viendo los resultados de la prueba usaré **testing** porque es el más rápido.

---

## Biblioteca de aserciones

### Criterios

1. Tiempo que tarda en ejecutarse, media de go test medida con hyperfine. Evitando usar la caché de Go y para medir el coste real de compilar y ejecutar los tests.
2. En caso de que dos bibliotecas obtengan resultados muy similares se hará un desempate midiendo el tiempo de un millón de aserciones y se elegirá la que sea más rápida en resolverlas.

### Opciones evaluadas

- stdlib
- testify 
- is
- go-cmp

### Pruebas y resultados

Para comparar las cuatro opciones en igualdad de condiciones, he adaptado las aserciones de CatalogarEjercicio a cada biblioteca manteniendo los mismos casos de prueba:

![Medición de las bibliotecas de aserciones](../media/aserciones.png)

Los resultados obtenidos tras 50 ejecuciones con hyperfine son:

- **stdlib:** 131.7 ms ± 1.7 ms
- **is:** 132.5 ms ± 1.9 ms
- **go-cmp:** 152.0 ms ± 1.8 ms
- **testify:** 220.5 ms ± 3.4 ms

Vemos que la diferencia entre stdlib e is es mínima por lo que hacemos el desempate:

#### Desempate

Resultados del desempate:

![Desempate](../media/desempate_aserciones.png)

- **stdlib:** 10.9 ms ± 0.2 ms
- **is:** 169.0 ms ± 1.2 ms

### Decisión

Viendo los resultados del desempate elijo usar stdlib (la biblioteca estándar de Go) ya que obtuvo un mejor resultado.


