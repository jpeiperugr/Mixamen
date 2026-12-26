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
		crearCriterio(t, "1.2", "Resolver ecuaciones y sistemas lineales"),
		crearCriterio(t, "2.1", "Aplicar ecuaciones en problemas"),
		crearCriterio(t, "10.1", "Representar una ecuación"),
		crearCriterio(t, "12.1", "Calcular la hipotenusa de un triángulo"),
	}
	saberes := []SaberBasico{
		crearSaber(t, "D.4.3", "Ecuaciones lineales"),
		crearSaber(t, "A.3.1", "Ecuaciones lineales"),
		crearSaber(t, "A.10.1", "Ecuaciones lineales"),
		crearSaber(t, "A.11.1", "Ecuaciones lineales"),
		crearSaber(t, "C.1.2", "Triángulos e hipotenusa"),
	}

	cat, err := NewCatalogo(criterios, saberes, diccionarioDePrueba(t))
	if err != nil {
		t.Fatalf("error inesperado al crear el catálogo de prueba: %v", err)
	}
	return cat
}

func TestIdentificarConceptos(t *testing.T) {
	dic, err := NewDiccionarioConceptos(
		[]string{
			"sin usar calculadora",
			"en función de",
			"hora y media",
		},
		map[string][]string{
			"tecnologia": {"calculadora"},
			"3d":         {"cilindro"},
		},
		[]EntradaConcepto{
			{Nombre: "máximo común divisor", Saberes: []string{"A.4.1"}},
			{Nombre: "divisor", Saberes: []string{"A.4.1"}},
			{Nombre: "porcentaje", Saberes: []string{"A.5.2"}},
			{Nombre: "velocidad media", Saberes: []string{"A.5.3"}},
			{Nombre: "interés simple", Saberes: []string{"A.6.1"}},
			{Nombre: "balance", Saberes: []string{"A.6.1"}},
			{Nombre: "área", Saberes: []string{"B.2.1"}, Contextos: map[string][]string{"3d": {"B.2.2"}}},
			{Nombre: "red plana", Saberes: []string{"B.2.2"}},
			{Nombre: "eje de simetría", Saberes: []string{"C.3.1"}},
			{Nombre: "ecuación", Saberes: []string{"D.4.3"}, Contextos: map[string][]string{"tecnologia": {"D.4.4"}}},
			{Nombre: "función", Saberes: []string{"D.5.1"}},
			{Nombre: "eje de simetría de la parábola", Saberes: []string{"D.5.2"}},
			{Nombre: "media", Saberes: []string{"E.1.4"}},
			{Nombre: "mediana", Saberes: []string{"E.1.4"}},
		},
	)
	if err != nil {
		t.Fatalf("error inesperado creando diccionario: %v", err)
	}

	saberes := []SaberBasico{
		crearSaber(t, "A.4.1", "Divisores"),
		crearSaber(t, "A.5.2", "Porcentajes"),
		crearSaber(t, "A.5.3", "Proporcionalidad"),
		crearSaber(t, "A.6.1", "Finanzas"),
		crearSaber(t, "B.2.1", "Áreas"),
		crearSaber(t, "B.2.2", "Representaciones 3D"),
		crearSaber(t, "C.3.1", "Simetrías"),
		crearSaber(t, "D.4.3", "Ecuaciones"),
		crearSaber(t, "D.4.4", "Ecuaciones con tecnología"),
		crearSaber(t, "D.5.1", "Funciones"),
		crearSaber(t, "D.5.2", "Representaciones de funciones"),
		crearSaber(t, "E.1.4", "Medidas de localización"),
	}
	cat, err := NewCatalogo(nil, saberes, dic)
	if err != nil {
		t.Fatalf("error inesperado creando catálogo: %v", err)
	}

	casos := []struct {
		nombre    string
		enunciado string
		conceptos []string
		codigos   []string
	}{
		{
			nombre:    "rechaza prosa pedagógica",
			enunciado: "María trabaja en grupo con otras personas y toma decisiones sobre su aprendizaje",
		},
		{
			nombre:    "ignora en función de",
			enunciado: "En función de sus lados",
		},
		{
			nombre:    "ignora hora y media",
			enunciado: "hora y media",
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
			nombre:    "reconoce plural irregular intereses",
			enunciado: "Calcula los intereses simples",
			conceptos: []string{"interés simple"},
			codigos:   []string{"A.6.1"},
		},
		{
			nombre:    "reconoce plural irregular redes",
			enunciado: "Dibuja las redes planas",
			conceptos: []string{"red plana"},
			codigos:   []string{"B.2.2"},
		},
		{
			nombre:    "no convierte balances en balancez",
			enunciado: "Compara los balances",
			conceptos: []string{"balance"},
			codigos:   []string{"A.6.1"},
		},
		{
			nombre:    "reconoce ejes y prioriza eje de simetría de la parábola",
			enunciado: "Halla los ejes de simetría de la parábola",
			conceptos: []string{"eje de simetría de la parábola"},
			codigos:   []string{"D.5.2"},
		},
		{
			nombre:    "no confunde media con mediante",
			enunciado: "Calcula la media y la mediana mediante 3, 5, 7, 9",
			conceptos: []string{"media", "mediana"},
			codigos:   []string{"E.1.4"},
		},
		{
			nombre:    "prioriza velocidad media frente a media",
			enunciado: "Calcula la velocidad media de un coche",
			conceptos: []string{"velocidad media"},
			codigos:   []string{"A.5.3"},
		},
		{
			nombre:    "prioriza locución compuesta sobre palabra suelta",
			enunciado: "Calcula el máximo común divisor de 12 y 18",
			conceptos: []string{"máximo común divisor"},
			codigos:   []string{"A.4.1"},
		},
		{
			nombre:    "sin tecnología no añade D.4.4",
			enunciado: "Resuelve la ecuación 2x + 3 = 7",
			conceptos: []string{"ecuación"},
			codigos:   []string{"D.4.3"},
		},
		{
			nombre:    "con sin usar calculadora no activa D.4.4",
			enunciado: "Resuelve la ecuación sin usar calculadora",
			conceptos: []string{"ecuación"},
			codigos:   []string{"D.4.3"},
		},
		{
			nombre:    "con calculadora añade D.4.4",
			enunciado: "Resuelve la ecuación 2x + 3 = 7 con calculadora",
			conceptos: []string{"ecuación"},
			codigos:   []string{"D.4.3", "D.4.4"},
		},
		{
			nombre:    "sin figura 3D no añade B.2.2",
			enunciado: "Calcula el área de un rectángulo",
			conceptos: []string{"área"},
			codigos:   []string{"B.2.1"},
		},
		{
			nombre:    "con figura 3D sí añade B.2.2",
			enunciado: "Calcula el área de un cilindro",
			conceptos: []string{"área"},
			codigos:   []string{"B.2.1", "B.2.2"},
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

	t.Run("rechaza diccionario con duplicados o contexto desconocido", func(t *testing.T) {
		if _, err := NewDiccionarioConceptos(nil, nil, []EntradaConcepto{
			{Nombre: "ecuación", Saberes: []string{"D.4.3"}},
			{Nombre: "ecuaciones", Saberes: []string{"D.4.3"}},
		}); err == nil {
			t.Fatal("se esperaba error por concepto duplicado tras normalizar")
		}
		if _, err := NewDiccionarioConceptos(nil, nil, []EntradaConcepto{
			{Nombre: "ecuación", Saberes: []string{"D.4.3"}, Contextos: map[string][]string{"tecnologia": {"D.4.4"}}},
		}); err == nil {
			t.Fatal("se esperaba error por contexto desconocido")
		}
	})
}

func TestNewCatalogo(t *testing.T) {
	t.Run("permite consultar criterios y saberes ignorando espacios", func(t *testing.T) {
		cat := catalogoDePrueba(t)

		if _, err := cat.Criterio(" 2.1 "); err != nil {
			t.Fatalf("error inesperado al consultar criterio existente: %v", err)
		}
		if _, err := cat.Saber(" D.4.3 "); err != nil {
			t.Fatalf("error inesperado al consultar saber existente: %v", err)
		}
	})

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

func TestObjetosCurriculares(t *testing.T) {
	crit := crearCriterio(t, "1.1", "Interpretar problemas organizando datos y fracciones")

	obtenida := crit.afinidad([]string{"dato", "fraccion", "problema"})
	if obtenida != 3 {
		t.Fatalf("afinidad = %d, esperada 3", obtenida)
	}
	if ajena := crit.afinidad([]string{"hipotenusa"}); ajena != 0 {
		t.Fatalf("afinidad para concepto ajeno = %d, esperada 0", ajena)
	}

}

func TestCatalogarEjercicio(t *testing.T) {
	t.Run("ordena por afinidad, desempata numéricamente y limita a tres vínculos", func(t *testing.T) {
		cat := catalogoDePrueba(t)

		ej, err := cat.CatalogarEjercicio("Resuelve la ecuación 2x + 3 = 7")
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}

		esperadosConceptos := []string{"ecuación"}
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
		esperadosSaberes := []string{"A.3.1", "A.10.1", "A.11.1"}
		if !slices.Equal(codigosSaberes, esperadosSaberes) {
			t.Fatalf("saberes = %v, esperados %v", codigosSaberes, esperadosSaberes)
		}
	})

	t.Run("rechaza entradas inválidas o sin coincidencias", func(t *testing.T) {
		catSoloCrit, err := NewCatalogo([]CriterioEvaluacion{crearCriterio(t, "1.1", "Derivada de una función")}, nil, DiccionarioConceptos{})
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		dicSoloEcuacion, err := NewDiccionarioConceptos(nil, nil, []EntradaConcepto{
			{Nombre: "ecuación", Saberes: []string{"D.4.3"}},
		})
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		catSoloSaber, err := NewCatalogo(nil, []SaberBasico{crearSaber(t, "D.4.3", "Ecuaciones lineales")}, dicSoloEcuacion)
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
			{"sin vínculos curriculares", catalogoDePrueba(t), "Juan compra una camiseta de 20 euros", "conceptos"},
			{"sin criterios coincidentes", catSoloSaber, "Resuelve la ecuación", "criterios"},
			{"sin saberes coincidentes", catSoloCrit, "Calcula la derivada", "conceptos"},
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
}

func diccionarioDePrueba(t *testing.T) DiccionarioConceptos {
	t.Helper()
	dic, err := NewDiccionarioConceptos(
		nil,
		map[string][]string{"tecnologia": {"calculadora"}},
		[]EntradaConcepto{
			{Nombre: "ecuación", Saberes: []string{"D.4.3"}},
			{Nombre: "hipotenusa", Saberes: []string{"C.1.2"}},
			{Nombre: "triángulo", Saberes: []string{"C.1.2"}},
		},
	)
	if err != nil {
		t.Fatalf("error inesperado al crear diccionario de prueba: %v", err)
	}
	return dic
}
