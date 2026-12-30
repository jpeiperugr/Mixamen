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

func crearSaber(t *testing.T, codigo, descripcion string) SaberBasico {
	t.Helper()
	saber, err := NewSaberBasico(codigo, descripcion)
	if err != nil {
		t.Fatalf("error inesperado al crear saber %q: %v", codigo, err)
	}
	return saber
}

func catalogoDePrueba(t *testing.T) *Catalogo {
	t.Helper()
	criterios := []CriterioEvaluacion{
		crearCriterio(t, "1.2", "Aplicar herramientas y estrategias apropiadas que contribuyan a la resolución de problemas."),
		crearCriterio(t, "1.3", "Obtener soluciones matemáticas de un problema, activando los conocimientos y utilizando las herramientas tecnológicas necesarias."),
	}
	saberes := []SaberBasico{
		crearSaber(t, "A.4.1", "Factores, múltiplos y divisores. Factorización en números primos para resolver problemas: estrategias y herramientas."),
		crearSaber(t, "A.5.2", "Porcentajes: comprensión y resolución de problemas."),
		crearSaber(t, "B.2.1", "Longitudes, áreas y volúmenes en figuras planas y tridimensionales: deducción, interpretación y aplicación."),
		crearSaber(t, "C.1.2", "Relaciones geométricas como la congruencia, la semejanza y la relación pitagórica en figuras planas y tridimensionales: identificación y aplicación."),
		crearSaber(t, "D.4.3", "Estrategias de búsqueda de soluciones en ecuaciones y sistemas lineales y ecuaciones cuadráticas en situaciones de la vida cotidiana."),
		crearSaber(t, "E.1.4", "Medidas de localización: interpretación y cálculo con apoyo tecnológico en situaciones reales."),
	}

	cat, err := NewCatalogo(criterios, saberes, diccionarioDePrueba(t))
	if err != nil {
		t.Fatalf("error inesperado al crear el catálogo de prueba: %v", err)
	}
	return cat
}

func TestIdentificarConceptos(t *testing.T) {
	cat := catalogoDePrueba(t)

	casos := []struct {
		nombre    string
		enunciado string
		conceptos []string
		codigos   []string
	}{
		{
			nombre:    "rechaza texto sin conceptos",
			enunciado: "María trabaja en grupo con otras personas y toma decisiones sobre su aprendizaje",
		},
		{
			nombre:    "reconoce el símbolo de porcentaje",
			enunciado: "Calcula el 20% de 150",
			conceptos: []string{"porcentaje"},
			codigos:   []string{"A.5.2"},
		},
		{
			nombre:    "normaliza tilde descompuesta NFD",
			enunciado: "ecuacio\u0301n",
			conceptos: []string{"ecuación"},
			codigos:   []string{"D.4.3"},
		},
		{
			nombre:    "no confunde media con mediante",
			enunciado: "Calcula la media mediante 3, 5, 7, 9",
			conceptos: []string{"media"},
			codigos:   []string{"E.1.4"},
		},
		{
			nombre:    "prioriza locución compuesta sobre palabra suelta",
			enunciado: "Calcula el máximo común divisor de 12 y 18",
			conceptos: []string{"máximo común divisor"},
			codigos:   []string{"A.4.1"},
		},
	}

	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			con, cod := cat.identificarConceptos(tc.enunciado)
			if !slices.Equal(con, tc.conceptos) {
				t.Fatalf("conceptos = %v, esperado %v", con, tc.conceptos)
			}
			if !slices.Equal(cod, tc.codigos) {
				t.Fatalf("saberes = %v, esperado %v", cod, tc.codigos)
			}
		})
	}

	t.Run("rechaza diccionario inválido", func(t *testing.T) {
		casosErr := []struct {
			nombre   string
			entradas []EntradaConcepto
		}{
			{
				nombre:   "concepto vacío",
				entradas: []EntradaConcepto{{Nombre: "   ", Saberes: []string{"D.4.3"}}},
			},
			{
				nombre: "concepto duplicado tras normalizar",
				entradas: []EntradaConcepto{
					{Nombre: "ecuación", Saberes: []string{"D.4.3"}},
					{Nombre: "  ECUACION ", Saberes: []string{"D.4.3"}},
				},
			},
			{
				nombre:   "concepto sin saberes",
				entradas: []EntradaConcepto{{Nombre: "ecuación"}},
			},
			{
				nombre:   "código de saber vacío",
				entradas: []EntradaConcepto{{Nombre: "ecuación", Saberes: []string{"  "}}},
			},
		}

		for _, tc := range casosErr {
			t.Run(tc.nombre, func(t *testing.T) {
				if _, err := NewDiccionarioConceptos(tc.entradas); err == nil {
					t.Fatal("se esperaba error al crear el diccionario")
				}
			})
		}
	})
}

func TestNewCatalogo(t *testing.T) {
	t.Run("rechaza entradas inválidas o duplicadas", func(t *testing.T) {
		crit := crearCriterio(t, "1.1", "Ecuaciones lineales")
		saber := crearSaber(t, "A.1.1", "Ecuaciones lineales")

		casos := []struct {
			nombre      string
			criterios   []CriterioEvaluacion
			saberes     []SaberBasico
			diccionario DiccionarioConceptos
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
			{
				nombre:      "diccionario con saber inexistente",
				diccionario: diccionarioDePrueba(t),
			},
		}

		for _, tc := range casos {
			t.Run(tc.nombre, func(t *testing.T) {
				if _, err := NewCatalogo(tc.criterios, tc.saberes, tc.diccionario); err == nil {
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

func TestCatalogarEjercicio(t *testing.T) {
	t.Run("vincula los saberes del diccionario y deja aviso sin criterio automático", func(t *testing.T) {
		cat := catalogoDePrueba(t)

		ej, err := cat.CatalogarEjercicio("Calcula el máximo común divisor, el área, la hipotenusa y la media de una ecuación")
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}

		esperadosConceptos := []string{"ecuación", "hipotenusa", "media", "máximo común divisor", "área"}
		if !slices.Equal(ej.Conceptos(), esperadosConceptos) {
			t.Fatalf("conceptos = %v, esperados %v", ej.Conceptos(), esperadosConceptos)
		}

		var codigosSaberes []string
		for _, s := range ej.Saberes() {
			codigosSaberes = append(codigosSaberes, s.Codigo())
		}
		esperadosSaberes := []string{"A.4.1", "B.2.1", "C.1.2", "D.4.3", "E.1.4"}
		if !slices.Equal(codigosSaberes, esperadosSaberes) {
			t.Fatalf("saberes = %v, esperados %v", codigosSaberes, esperadosSaberes)
		}

		if len(ej.Criterios()) != 0 {
			t.Fatalf("no deberían asignarse criterios comodín, obtenidos: %v", ej.Criterios())
		}
		if ej.Aviso() == "" {
			t.Fatalf("se esperaba aviso de criterio pendiente; aviso=%q", ej.Aviso())
		}
	})

	t.Run("rechaza entradas inválidas o sin conceptos reconocibles", func(t *testing.T) {
		casos := []struct {
			nombre      string
			enunciado   string
			errEsperado string
		}{
			{"enunciado vacío", "   ", "vacío"},
			{"sin conceptos aislables", "el de la año", "conceptos"},
			{"sin vínculos curriculares", "Juan compra una camiseta de 20 euros", "conceptos"},
		}

		for _, tc := range casos {
			t.Run(tc.nombre, func(t *testing.T) {
				cat := catalogoDePrueba(t)
				_, err := cat.CatalogarEjercicio(tc.enunciado)
				if err == nil || !strings.Contains(err.Error(), tc.errEsperado) {
					t.Fatalf("error = %v, se esperaba que contuviera %q", err, tc.errEsperado)
				}
			})
		}
	})

	t.Run("rechaza ejercicios duplicados ignorando mayúsculas y espacios extra", func(t *testing.T) {
		cat := catalogoDePrueba(t)

		if _, err := cat.CatalogarEjercicio("Calcula la hipotenusa"); err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if _, err := cat.CatalogarEjercicio("  CALCULA   la hipotenusa "); err == nil {
			t.Fatal("se esperaba error al catalogar un ejercicio duplicado")
		}
	})
}

func diccionarioDePrueba(t *testing.T) DiccionarioConceptos {
	t.Helper()
	dic, err := NewDiccionarioConceptos([]EntradaConcepto{
		{Nombre: "máximo común divisor", Saberes: []string{"A.4.1"}},
		{Nombre: "divisor", Saberes: []string{"A.4.1"}},
		{Nombre: "porcentaje", Saberes: []string{"A.5.2"}},
		{Nombre: "área", Saberes: []string{"B.2.1"}},
		{Nombre: "hipotenusa", Saberes: []string{"C.1.2"}},
		{Nombre: "ecuación", Saberes: []string{"D.4.3"}},
		{Nombre: "media", Saberes: []string{"E.1.4"}},
	})
	if err != nil {
		t.Fatalf("error inesperado al crear diccionario de prueba: %v", err)
	}
	return dic
}
