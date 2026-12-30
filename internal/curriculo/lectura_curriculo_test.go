package curriculo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jpeiperugr/Mixamen/internal/mixamen"
)

func TestCargarCatalogoHTMLReal(t *testing.T) {
	rutaHTML := filepath.Join("testdata", "curriculo_1_3_eso.html")

	catalogo, err := CargarCatalogoHTML(rutaHTML, mixamen.DiccionarioConceptos{})
	if err != nil {
		t.Fatalf("no debería fallar cargando el currículo real: %v", err)
	}
	if catalogo == nil {
		t.Fatal("el catálogo devuelto no debería ser nil")
	}

	t.Run("extrae criterio 8.1 y saber F.1.2 reales sin HTML residual", func(t *testing.T) {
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

	t.Run("extrae saberes C.1.2 y E.1.4 exactos sin entidades HTML residuales", func(t *testing.T) {
		esperados := map[string]string{
			"C.1.2": "Relaciones geométricas como la congruencia, la semejanza y la relación pitagórica en figuras planas y tridimensionales: identificación y aplicación.",
			"E.1.4": "Medidas de localización: interpretación y cálculo con apoyo tecnológico en situaciones reales.",
		}
		for codigo, esperado := range esperados {
			saber, err := catalogo.Saber(codigo)
			if err != nil {
				t.Fatalf("no se encontró el saber %s: %v", codigo, err)
			}
			desc := saber.Descripcion()
			if strings.ContainsAny(desc, "<>&") {
				t.Fatalf("saber %s con HTML o entidades sin limpiar: %q", codigo, desc)
			}
			if desc != esperado {
				t.Fatalf("saber %s inesperado:\nobtenido: %q\nesperado: %q", codigo, desc, esperado)
			}
		}
	})
}

func TestCargarCatalogoHTMLErrores(t *testing.T) {
	dir := t.TempDir()

	casos := []struct {
		nombre      string
		ruta        string
		contenido   string
		crear       bool
		errEsperado string
	}{
		{
			nombre:      "archivo inexistente",
			ruta:        filepath.Join(dir, "no-existe.html"),
			crear:       false,
			errEsperado: "no se pudo leer",
		},
		{
			nombre:      "archivo vacio",
			ruta:        filepath.Join(dir, "vacio.html"),
			contenido:   "",
			crear:       true,
			errEsperado: "sección de saberes básicos",
		},
		{
			nombre:      "sin criterios",
			ruta:        filepath.Join(dir, "sin-criterios.html"),
			contenido:   "<strong>Saberes básicos</strong>",
			crear:       true,
			errEsperado: "no se encontraron criterios",
		},
		{
			nombre:      "sin saberes",
			ruta:        filepath.Join(dir, "sin-saberes.html"),
			contenido:   "<li>1.1. Criterio de prueba</li><strong>Saberes básicos</strong>",
			crear:       true,
			errEsperado: "no se encontraron saberes",
		},
		{
			nombre:      "criterio duplicado",
			ruta:        filepath.Join(dir, "criterio-duplicado.html"),
			contenido:   "<li>1.1. Primero</li><li>1.1. Segundo</li>\n<strong>Saberes básicos</strong>\n<strong>A. Bloque</strong>\n<li>1. Apartado\n<li>Item</li>\n</li>",
			crear:       true,
			errEsperado: "criterio duplicado",
		},
		{
			nombre:      "saber duplicado",
			ruta:        filepath.Join(dir, "saber-duplicado.html"),
			contenido:   "<li>1.1. Criterio</li>\n<strong>Saberes básicos</strong>\n<strong>A. Bloque</strong>\n<li>1. Apartado\n<li>Uno</li>\n</li>\n<strong>A. Otro bloque</strong>\n<li>1. Apartado\n<li>Dos</li>\n</li>",
			crear:       true,
			errEsperado: "saber básico duplicado",
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			if caso.crear {
				if err := os.WriteFile(caso.ruta, []byte(caso.contenido), 0o600); err != nil {
					t.Fatalf("no se pudo crear el fichero temporal: %v", err)
				}
			}
			_, err := CargarCatalogoHTML(caso.ruta, mixamen.DiccionarioConceptos{})
			if err == nil || !strings.Contains(err.Error(), caso.errEsperado) {
				t.Fatalf("caso %q: error = %v, se esperaba que contuviera %q", caso.nombre, err, caso.errEsperado)
			}
		})
	}
}
