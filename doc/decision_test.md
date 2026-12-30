# Elección de herramientas de test

Todas las comparativas se realizaron en módulos de Go independientes y temporales (un go.mod aislado por opción, eliminados tras obtener las mediciones).

## Criterios de búsqueda

- Fuentes revisadas (pkg.go.dev, Awesome Go, etc.).

Todas las opciones probadas cumplen como requisito previo la versión mínima de Go que marca go.mod (go 1.27.2).

## Test runner

### Criterios

Tiempo medio medido con hyperfine.

### Opciones evaluadas

- go test (https://pkg.go.dev/cmd/go#hdr-Test_packages).
- Ginkgo CLI (https://github.com/onsi/ginkgo).

### Pruebas y resultados

Pasemos con las mediciones del tiempo de ejecución con hyperfine:

![Medición de los test runners](../media/runners.png)

- **go test:** 131.4 ms ± 2.1 ms
- **Ginkgo CLI:** 141.0 ms ± 2.1 ms

### Decisión

Elijo **go test** porque es más rápido.

---

## Framework de tests

### Criterios

1. Estilo de escritura de los tests (clásico/imperativo de Go frente a BDD).
2. Lo que tarda en ejecutarse con el test runner elegido, media medida con hyperfine.

### Opciones evaluadas

- testing (https://pkg.go.dev/testing)
- Ginkgo (https://github.com/onsi/ginkgo)
- GoConvey (https://github.com/smartystreets/goconvey)

### Pruebas y resultados

Sobre los framework que voy a comparar hay dos bloques en cuanto al estilo del framework, el primero es testing que cuyo estilo es Go normal con if y t.Error/t.Fatal, el segundo son Ginkgo y GoConvey que usan un estilo BDD.

Lo bueno que tiene el estilo BDD frente al de testing es que usa un lenguaje más natural.
Lo bueno que tiene testing frente al estilo BDD es que es código Go normal.

En mi caso prefiero usar código normal de Go por no mezclar las cosas.

Los tres permiten escribir tests auto-validables porque devuelven PASS/FAIL automáticamente. Pero el cómo lo hace cada uno es diferente:

- GoConvey trae aserciones incluidas (So)
- Ginkgo tiene que indicar los fallos a mano con Fail (o bien usar Gomega)
- testing tiene que indicar los fallos a mano con if y con t.Error/t.Fatal

Para medir los tres frameworks en igualdad de condiciones, he vuelto a adaptar CatalogarEjercicio a cada opción en carpetas aisladas. Después he medido 50 ejecuciones con hyperfine:

![Medición de los frameworks de tests](../media/frameworks.png)

Los tiempos obtenidos con hyperfine son:

- **testing:** 131.8 ms ± 2.1 ms
- **GoConvey:** 145.1 ms ± 1.7 ms
- **Ginkgo:** 344.9 ms ± 5.7 ms

### Decisión

Viendo los resultados de la prueba usaré **testing** porque es el más rápido y mantiene el estilo de Go.

---

## Biblioteca de aserciones

### Criterios

1. Tiempo que tarda en ejecutarse, media de go test medida con hyperfine.
2. En caso de que dos bibliotecas obtengan resultados muy similares se priorizará no añadir dependencias externas al proyecto.

### Opciones evaluadas

- sin biblioteca externa (if + testing) (https://pkg.go.dev/testing)
- testify (https://github.com/stretchr/testify)
- is (https://github.com/matryer/is)

### Pruebas y resultados

Para comparar las tres opciones en igualdad de condiciones, he adaptado las aserciones de CatalogarEjercicio a cada biblioteca manteniendo los mismos casos de prueba:

![Medición de las bibliotecas de aserciones](../media/aserciones.png)
(Se descarta go-cmp, presente en la imagen, por no ser una biblioteca de aserciones, sino comparador de valores)

Los resultados obtenidos tras 50 ejecuciones con hyperfine son:

- **sin biblioteca externa (if + testing):** 131.7 ms ± 1.7 ms
- **is:** 132.5 ms ± 1.9 ms
- **testify:** 220.5 ms ± 3.4 ms

### Decisión

Dado que entre sin biblioteca externa e is han tenido resultados tan similares y que sus márgenes de error se solapa, aplico el segundo criterio de no añadir dependencias externas y me quedo sin usar bibliotecas externas (if + testing).


