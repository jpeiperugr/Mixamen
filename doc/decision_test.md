# Elección de herramientas de test (Issue #28)

En este archivo se argumenta la decisión del test runner y la biblioteca de aserciones que se van a utilizar en el proyecto.

Para que se entienda la decisión primero voy a explicar que es y para que sirve cada herramienta:

- **Test runner:** busca los ficheros *_test.go*, ejecuta las pruebas y subtests, y muestra los resultados. En Go se hace con el comando **go test** integrado en la propia distribución del lenguaje, o con runners externos como gotestsum o richgo.
- **Marco de pruebas:** proporcionan la estructura para definir los tests (func TestXxx(t \*testing.T)), agrupar subtests (t.Run), marcar funciones auxiliares (t.Helper) y registrar fallos (t.Fatalf). En Go lo aporta el paquete estándar *testing*.
- **Biblioteca de aserciones:** son las funciones que comparan el valor obtenido con el esperado y marcan el fallo si no coinciden. Go no incluye una biblioteca de aserciones propiamente dicha, sino que emplea comparaciones nativas del lenguaje (if) y se apoya en funciones de la biblioteca estándar como **errors.Is** o **slices.Equal**, o con bibliotecas externas como testify/assert, matryer/is o ginkgo/gomega.

## Criterios

Para buscar alternativas he revisado la documentación oficial de la biblioteca estándar de Go (pkg.go.dev/std), el índice oficial de paquetes (pkg.go.dev) y el catálogo Awesome Go (sección Testing), filtrando por herramientas activas, mantenidas y compatibles con la versión de Go elegida para este proyecto (1.27). Las opciones evaluadas son:

- **Test runners:** go test (nativo), gotestsum y richgo.

- **Bibliotecas de aserciones / marcos:** biblioteca estándar (testing + errors.Is / slices.Equal), testify/assert, matryer/is y ginkgo/gomega.

Para aceptar o descartar cada opción he establecido tres criterios de aceptación:

- **Sin dependencias externas ni herramientas adicionales:** no debe añadir paquetes de terceros en go.mod ni requerir instalar binarios externos fuera de la cadena estándar de Go en cada entorno o CI.

- **Sin escritura en el directorio de código:** al lanzar los tests no se puede crear ningún fichero temporal ni *lockfile* dentro del directorio donde están los fuentes.

- **Agrupar pruebas, comprobar errores y ver cobertura:** debe permitir organizar casos en subtests dentro de una misma función, comprobar errores esperados y medir la cobertura del código.

## Decisión

He elegido **go test como *test runner*** y **el paquete estándar testing junto con las comprobaciones nativas del lenguaje (if, errors.Is, slices.Equal) como marco de pruebas y aserciones**.

  

- Descarto **testify/assert**, **matryer/is** y **ginkgo/gomega** porque al importarse en los ficheros *_test.go obligan a añadir dependencias externas en go.mod y go.sum.

- Descarto **gotestsum** y **richgo** porque, aunque se instalan con go install como binarios CLI y no modifican go.mod, obligan a instalar y mantener una herramienta externa fuera de la distribución estándar de Go cuando go test -v -cover ya ofrece salida detallada y cálculo de cobertura de serie.

  
Con lo que trae Go de serie no se añade nada a go.mod, la caché de ejecución se guarda fuera de la carpeta del proyecto (GOCACHE) y podemos agrupar casos en *table-driven tests* con t.Run, verificar errores con errors.Is y medir cobertura con go test -cover sin instalar nada más.

## Principios F.I.R.S.T. aplicados en los tests

- **Fast (Rápidos):** los tests se ejecutan en memoria sobre Catalogo, sin leer ficheros ni usar red, así que tardan milisegundos.
- **Independent (Independientes):** cada test crea su propio Catalogo nuevo, por lo que una prueba nunca afecta a las demás.
- **Repeatable (Repetibles):** usan siempre los mismos datos de entrada y ordenan los resultados (ya que en Go los map no tienen orden fijo) para dar la misma salida en cualquier entorno.
- **Self-validating (Autovalidables):** cada test comprueba por sí solo si pasa o falla con t.Fatalf y errors.Is, sin tener que revisar nada a mano.
- **Timely (Oportunos):** se escriben junto a cada *issue* antes de dar por terminada cada función de la lógica de negocio.