package datos

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCargarCatalogoHTMLReal(t *testing.T) {
	rutaHTML := filepath.Join("testdata", "curriculo_1_3_eso.html")

	catalogo, err := CargarCatalogoHTML(rutaHTML)
	if err != nil {
		t.Fatalf("no debería fallar cargando el currículo real: %v", err)
	}
	if catalogo == nil {
		t.Fatal("el catálogo devuelto no debería ser nil")
	}

	t.Run("extrae criterios y saberes reales sin HTML residual", func(t *testing.T) {
		crit, err := catalogo.Criterio("8.1")
		if err != nil {
			t.Fatalf("no se encontró el criterio 8.1")
		}
		descCrit := crit.Descripcion()
		if descCrit == "" || strings.ContainsAny(descCrit, "<>") || strings.Contains(descCrit, "&aacute;") {
			t.Fatalf("descripción de criterio inválida o sin limpiar: %q", descCrit)
		}
		const esperadoCrit = "Comunicar información utilizando el lenguaje matemático apropiado, utilizando diferentes medios, incluidos los digitales, oralmente y por escrito, al describir, explicar y justificar razonamientos, procedimientos y conclusiones."
		if !strings.Contains(descCrit, esperadoCrit) {
			t.Fatalf("criterio 8.1 inesperado:\nobtenido: %q\ndebía contener: %q", descCrit, esperadoCrit)
		}

		saber, err := catalogo.Saber("F.1.2")
		if err != nil {
			t.Fatalf("no se encontró el saber esperado")
		}
		descSaber := saber.Descripcion()
		if descSaber == "" || strings.ContainsAny(descSaber, "<>") || strings.Contains(descSaber, "&nbsp;") {
			t.Fatalf("descripción de saber inválida o sin limpiar: %q", descSaber)
		}
		const esperadoSaber = "Estrategias de fomento de la curiosidad, la iniciativa, la perseverancia y la resiliencia en el aprendizaje de las matemáticas."
		if !strings.Contains(descSaber, esperadoSaber) {
			t.Fatalf("saber F.1.2 inesperado:\nobtenido: %q\ndebía contener: %q", descSaber, esperadoSaber)
		}
	})
}

func TestCargarCatalogoHTMLErrores(t *testing.T) {
	dir := t.TempDir()

	casos := []struct {
		nombre    string
		ruta      string
		contenido string
		crear     bool
	}{
		{
			nombre: "archivo inexistente",
			ruta:   filepath.Join(dir, "no-existe.html"),
			crear:  false,
		},
		{
			nombre:    "archivo vacio",
			ruta:      filepath.Join(dir, "vacio.html"),
			contenido: "",
			crear:     true,
		},
		{
			nombre:    "sin criterios",
			ruta:      filepath.Join(dir, "sin-criterios.html"),
			contenido: "<strong>Saberes básicos</strong>",
			crear:     true,
		},
		{
			nombre:    "sin saberes",
			ruta:      filepath.Join(dir, "sin-saberes.html"),
			contenido: "<li>1.1. Criterio de prueba</li><strong>Saberes básicos</strong>",
			crear:     true,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			if caso.crear {
				if err := os.WriteFile(caso.ruta, []byte(caso.contenido), 0o600); err != nil {
					t.Fatalf("no se pudo crear el fichero temporal: %v", err)
				}
			}
			if _, err := CargarCatalogoHTML(caso.ruta); err == nil {
				t.Fatalf("se esperaba error para %q", caso.nombre)
			}
		})
	}
}
