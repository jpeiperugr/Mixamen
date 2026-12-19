package mixamen

import (
	"slices"
	"strings"
	"testing"
)

func crearCriterio(t *testing.T, codigo, descripcion string) CriterioEvaluacion {
	t.Helper()
	crit, err := NewCriterioEvaluacion(codigo, descripcion)
	if err != nil {
		t.Fatalf("error inesperado al crear criterio %q: %v", codigo, err)
	}
	return crit
}

func crearSaber(t *testing.T, codigo, bloque, descripcion string) SaberBasico {
	t.Helper()
	saber, err := NewSaberBasico(codigo, bloque, descripcion)
	if err != nil {
		t.Fatalf("error inesperado al crear saber %q: %v", codigo, err)
	}
	return saber
}

func catalogoDePrueba(t *testing.T) *Catalogo {
	t.Helper()
	criterios := []CriterioEvaluacion{
		crearCriterio(t, "1.2", "Resolver ecuaciones y sistemas lineales"),
		crearCriterio(t, "2.1", "Aplicar ecuaciones en problemas"),
		crearCriterio(t, "10.1", "Representar una ecuación"),
		crearCriterio(t, "12.1", "Calcular la hipotenusa de un triángulo"),
	}
	saberes := []SaberBasico{
		crearSaber(t, "A.2.1", "Sentido algebraico", "Ecuaciones lineales"),
		crearSaber(t, "A.3.1", "Sentido algebraico", "Ecuaciones lineales"),
		crearSaber(t, "A.10.1", "Sentido algebraico", "Ecuaciones lineales"),
		crearSaber(t, "A.11.1", "Sentido algebraico", "Ecuaciones lineales"),
		crearSaber(t, "C.1.1", "Sentido espacial", "Triángulos e hipotenusa"),
	}

	cat, err := NewCatalogo(criterios, saberes)
	if err != nil {
		t.Fatalf("error inesperado al crear el catálogo de prueba: %v", err)
	}
	return cat
}

func TestAislarConceptos(t *testing.T) {
	casos := []struct {
		nombre   string
		texto    string
		esperado []string
	}{
		{
			nombre:   "normaliza tildes, mayúsculas, puntuación y descarta palabras cortas",
			texto:    "Año de 2026: ¡Cálculo con FRACCIONES, y área!",
			esperado: []string{"area", "calculo", "fraccion"},
		},
		{
			nombre:   "iguala plurales y singulares sin mutilar palabras",
			texto:    "variables variable simples simple grandes grande piramides piramide vertices vertice indices indice raices raiz analisis",
			esperado: []string{"analisis", "grande", "indice", "piramide", "raiz", "simple", "variable", "vertice"},
		},
		{
			nombre:   "descarta palabras vacías y deduplica",
			texto:    "Sentido cotidiano resolver entonces ecuación ecuación unas esos",
			esperado: []string{"ecuacion"},
		},
		{
			nombre:   "conserva palabras invariables acabadas en s",
			texto:    "menos lunes martes analisis",
			esperado: []string{"analisis", "lunes", "martes", "menos"},
		},
		{
			nombre:   "devuelve vacío si no hay conceptos aislables",
			texto:    "el de la año 123",
			esperado: nil,
		},
	}

	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			obtenido := aislarConceptos(tc.texto)
			if !slices.Equal(obtenido, tc.esperado) {
				t.Fatalf("aislarConceptos(%q) = %v, esperado %v", tc.texto, obtenido, tc.esperado)
			}
		})
	}
}

func TestNewCatalogo(t *testing.T) {
	t.Run("permite consultar criterios y saberes ignorando espacios", func(t *testing.T) {
		cat := catalogoDePrueba(t)

		if _, err := cat.Criterio(" 2.1 "); err != nil {
			t.Fatalf("error inesperado al consultar criterio existente: %v", err)
		}
		if _, err := cat.Saber(" A.2.1 "); err != nil {
			t.Fatalf("error inesperado al consultar saber existente: %v", err)
		}
	})

	t.Run("rechaza entradas inválidas o duplicadas", func(t *testing.T) {
		crit := crearCriterio(t, "1.1", "Ecuaciones lineales")
		saber := crearSaber(t, "A.1.1", "Bloque A", "Ecuaciones lineales")

		casos := []struct {
			nombre    string
			criterios []CriterioEvaluacion
			saberes   []SaberBasico
		}{
			{
				nombre:    "criterio duplicado",
				criterios: []CriterioEvaluacion{crit, crit},
			},
			{
				nombre:  "saber duplicado",
				saberes: []SaberBasico{saber, saber},
			},
			{
				nombre:    "criterio con código vacío",
				criterios: []CriterioEvaluacion{{}},
			},
			{
				nombre:  "saber con código vacío",
				saberes: []SaberBasico{{}},
			},
		}

		for _, tc := range casos {
			t.Run(tc.nombre, func(t *testing.T) {
				if _, err := NewCatalogo(tc.criterios, tc.saberes); err == nil {
					t.Fatal("se esperaba error al construir el catálogo")
				}
			})
		}
	})

	t.Run("falla al consultar códigos inexistentes o vacíos", func(t *testing.T) {
		cat := catalogoDePrueba(t)

		casos := []struct {
			nombre   string
			consulta func(string) error
			codigo   string
		}{
			{"criterio inexistente", func(c string) error { _, err := cat.Criterio(c); return err }, "99.9"},
			{"criterio vacío", func(c string) error { _, err := cat.Criterio(c); return err }, "   "},
			{"saber inexistente", func(c string) error { _, err := cat.Saber(c); return err }, "Z.9.9"},
			{"saber vacío", func(c string) error { _, err := cat.Saber(c); return err }, ""},
		}

		for _, tc := range casos {
			t.Run(tc.nombre, func(t *testing.T) {
				if err := tc.consulta(tc.codigo); err == nil {
					t.Fatalf("se esperaba error para código %q", tc.codigo)
				}
			})
		}
	})
}

func TestObjetosCurriculares(t *testing.T) {
	t.Run("valida campos obligatorios en constructores", func(t *testing.T) {
		casos := []struct {
			nombre string
			crear  func() error
		}{
			{"criterio sin código", func() error { _, err := NewCriterioEvaluacion("  ", "desc"); return err }},
			{"criterio sin descripción", func() error { _, err := NewCriterioEvaluacion("1.1", "  "); return err }},
			{"saber sin código", func() error { _, err := NewSaberBasico("", "Bloque", "desc"); return err }},
			{"saber sin bloque", func() error { _, err := NewSaberBasico("A.1.1", "  ", "desc"); return err }},
			{"saber sin descripción", func() error { _, err := NewSaberBasico("A.1.1", "Bloque", "  "); return err }},
		}

		for _, tc := range casos {
			t.Run(tc.nombre, func(t *testing.T) {
				if err := tc.crear(); err == nil {
					t.Fatal("se esperaba error de validación")
				}
			})
		}
	})

	t.Run("calcula afinidad con conceptos normalizados", func(t *testing.T) {
		crit := crearCriterio(t, "1.1", "Interpretar problemas organizando datos y fracciones")

		obtenida := crit.afinidad([]string{"dato", "fraccion", "problema"})
		if obtenida != 3 {
			t.Fatalf("afinidad = %d, esperada 3", obtenida)
		}
		if ajena := crit.afinidad([]string{"hipotenusa"}); ajena != 0 {
			t.Fatalf("afinidad para concepto ajeno = %d, esperada 0", ajena)
		}
	})

	t.Run("no incluye el nombre del bloque en la afinidad del saber básico", func(t *testing.T) {
		saber := crearSaber(t, "A.1.1", "Sentido numérico", "Porcentajes y razones")

		if saber.Bloque() != "Sentido numérico" {
			t.Fatalf("bloque = %q, esperado %q", saber.Bloque(), "Sentido numérico")
		}
		if obtenida := saber.afinidad([]string{"numerico", "sentido"}); obtenida != 0 {
			t.Fatalf("afinidad por palabras del bloque = %d, esperada 0", obtenida)
		}
		if obtenida := saber.afinidad([]string{"porcentaje"}); obtenida != 1 {
			t.Fatalf("afinidad por concepto de descripción = %d, esperada 1", obtenida)
		}
	})
}

func TestCatalogarEjercicio(t *testing.T) {
	t.Run("ordena por afinidad, desempata numéricamente y limita a tres vínculos", func(t *testing.T) {
		cat := catalogoDePrueba(t)

		ej, err := cat.CatalogarEjercicio("Resuelve la ecuación lineal y el sistema")
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}

		esperadosConceptos := []string{"ecuacion", "lineal", "sistema"}
		if !slices.Equal(ej.Conceptos(), esperadosConceptos) {
			t.Fatalf("conceptos = %v, esperados %v", ej.Conceptos(), esperadosConceptos)
		}

		var codigosCrit []string
		for _, c := range ej.Criterios() {
			codigosCrit = append(codigosCrit, c.Codigo())
		}
		esperadosCrit := []string{"1.2", "2.1", "10.1"}
		if !slices.Equal(codigosCrit, esperadosCrit) {
			t.Fatalf("criterios = %v, esperados %v", codigosCrit, esperadosCrit)
		}

		var codigosSaberes []string
		for _, s := range ej.Saberes() {
			codigosSaberes = append(codigosSaberes, s.Codigo())
		}
		esperadosSaberes := []string{"A.2.1", "A.3.1", "A.10.1"}
		if !slices.Equal(codigosSaberes, esperadosSaberes) {
			t.Fatalf("saberes = %v, esperados %v", codigosSaberes, esperadosSaberes)
		}
	})

	t.Run("rechaza entradas inválidas o sin coincidencias", func(t *testing.T) {
		catSoloCrit, err := NewCatalogo([]CriterioEvaluacion{crearCriterio(t, "1.1", "Derivada de una función")}, nil)
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}

		casos := []struct {
			nombre      string
			cat         *Catalogo
			enunciado   string
			errEsperado string
		}{
			{"enunciado vacío", catalogoDePrueba(t), "   ", "vacío"},
			{"sin conceptos aislables", catalogoDePrueba(t), "el de la año", "conceptos"},
			{"sin criterios coincidentes", catalogoDePrueba(t), "Calcula la derivada del polinomio", "criterios"},
			{"sin saberes coincidentes", catSoloCrit, "Calcula la derivada", "saberes"},
		}

		for _, tc := range casos {
			t.Run(tc.nombre, func(t *testing.T) {
				_, err := tc.cat.CatalogarEjercicio(tc.enunciado)
				if err == nil || !strings.Contains(err.Error(), tc.errEsperado) {
					t.Fatalf("error = %v, se esperaba que contuviera %q", err, tc.errEsperado)
				}
			})
		}
	})

	t.Run("rechaza ejercicios duplicados ignorando mayúsculas y espacios extra", func(t *testing.T) {
		cat := catalogoDePrueba(t)

		if _, err := cat.CatalogarEjercicio("Calcula la hipotenusa del triángulo"); err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if _, err := cat.CatalogarEjercicio("  CALCULA   la hipotenusa   del triángulo "); err == nil {
			t.Fatal("se esperaba error al catalogar un ejercicio duplicado")
		}
	})

	t.Run("protege sus slices internos frente a mutaciones externas", func(t *testing.T) {
		cat := catalogoDePrueba(t)

		ej, err := cat.CatalogarEjercicio("Calcula la hipotenusa del triángulo")
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}

		conceptos := ej.Conceptos()
		criterios := ej.Criterios()
		saberes := ej.Saberes()
		if len(conceptos) == 0 || len(criterios) == 0 || len(saberes) == 0 {
			t.Fatalf("el ejercicio debería tener conceptos, criterios y saberes: %d, %d, %d", len(conceptos), len(criterios), len(saberes))
		}

		conceptos[0] = "alterado"
		criterios[0] = CriterioEvaluacion{}
		saberes[0] = SaberBasico{}

		if ej.Conceptos()[0] == "alterado" {
			t.Fatal("el slice interno de conceptos mutó al modificar la copia")
		}
		if ej.Criterios()[0].Codigo() == "" {
			t.Fatal("el slice interno de criterios mutó al modificar la copia")
		}
		if ej.Saberes()[0].Codigo() == "" {
			t.Fatal("el slice interno de saberes mutó al modificar la copia")
		}
	})
}
