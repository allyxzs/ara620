package main

// Demo determinística e offline: caldeira, estufa, aquário e rack com
// leituras fictícias de uma manhã. Os mesmos textos vivem em exemplo/
// (um teste garante que não divergem). Tokens são fictícios e só
// aparecem mascarados.

const registroDemo = `{
  "dispositivos": [
    {"id": "caldeira-01", "nome": "Caldeira da oficina", "token": "iot-demo-caldeira-7f3a",
     "sensores": [
       {"nome": "temperatura", "tipo": "temperatura", "unidade": "°C", "min": 60, "max": 90,
        "calibracao": {"deslocamento": 0.6, "escala": 1}},
       {"nome": "pressao", "tipo": "pressao", "unidade": "kPa", "min": 100, "max": 250}
     ]},
    {"id": "estufa-02", "nome": "Estufa do quintal", "token": "iot-demo-estufa-91bc",
     "sensores": [
       {"nome": "temperatura", "tipo": "temperatura", "unidade": "°C", "min": 18, "max": 30},
       {"nome": "umidade", "tipo": "umidade", "unidade": "%", "min": 40, "max": 80}
     ]},
    {"id": "aquario-03", "nome": "Aquário da sala", "token": "iot-demo-aquario-44d2",
     "sensores": [
       {"nome": "temperatura", "tipo": "temperatura", "unidade": "°C", "min": 22, "max": 27,
        "calibracao": {"deslocamento": -0.3, "escala": 1}},
       {"nome": "ph", "tipo": "ph", "unidade": "pH", "min": 6.5, "max": 7.5}
     ]},
    {"id": "rack-04", "nome": "Rack de servidores", "token": "iot-demo-rack-08e9",
     "sensores": [
       {"nome": "temperatura", "tipo": "temperatura", "unidade": "°C", "min": 18, "max": 27},
       {"nome": "co2", "tipo": "co2", "unidade": "ppm", "min": 400, "max": 1000}
     ]}
  ]
}
`

const leiturasDemo = `{"dispositivo":"caldeira-01","sensor":"temperatura","valor":71.2,"ts":"2026-12-15T06:00:00-03:00"}
{"dispositivo":"caldeira-01","sensor":"temperatura","valor":74.8,"ts":"2026-12-15T07:00:00-03:00"}
{"dispositivo":"caldeira-01","sensor":"temperatura","valor":77.1,"ts":"2026-12-15T08:00:00-03:00"}
{"dispositivo":"caldeira-01","sensor":"temperatura","valor":79.6,"ts":"2026-12-15T09:00:00-03:00"}
{"dispositivo":"caldeira-01","sensor":"temperatura","valor":81.8,"ts":"2026-12-15T10:00:00-03:00"}
{"dispositivo":"caldeira-01","sensor":"pressao","valor":182,"ts":"2026-12-15T06:00:00-03:00"}
{"dispositivo":"caldeira-01","sensor":"pressao","valor":196,"ts":"2026-12-15T07:00:00-03:00"}
{"dispositivo":"caldeira-01","sensor":"pressao","valor":214,"ts":"2026-12-15T08:00:00-03:00"}
{"dispositivo":"caldeira-01","sensor":"pressao","valor":238,"ts":"2026-12-15T09:00:00-03:00"}
{"dispositivo":"caldeira-01","sensor":"pressao","valor":268,"ts":"2026-12-15T10:00:00-03:00"}
{"dispositivo":"estufa-02","sensor":"temperatura","valor":21.4,"ts":"2026-12-15T06:00:00-03:00"}
{"dispositivo":"estufa-02","sensor":"temperatura","valor":22.8,"ts":"2026-12-15T07:00:00-03:00"}
{"dispositivo":"estufa-02","sensor":"temperatura","valor":24.1,"ts":"2026-12-15T08:00:00-03:00"}
{"dispositivo":"estufa-02","sensor":"temperatura","valor":25.3,"ts":"2026-12-15T09:00:00-03:00"}
{"dispositivo":"estufa-02","sensor":"temperatura","valor":26.0,"ts":"2026-12-15T10:00:00-03:00"}
{"dispositivo":"estufa-02","sensor":"umidade","valor":58,"ts":"2026-12-15T06:00:00-03:00"}
{"dispositivo":"estufa-02","sensor":"umidade","valor":63,"ts":"2026-12-15T07:00:00-03:00"}
{"dispositivo":"estufa-02","sensor":"umidade","valor":69,"ts":"2026-12-15T08:00:00-03:00"}
{"dispositivo":"estufa-02","sensor":"umidade","valor":77,"ts":"2026-12-15T09:00:00-03:00"}
{"dispositivo":"estufa-02","sensor":"umidade","valor":84,"ts":"2026-12-15T10:00:00-03:00"}
{"dispositivo":"aquario-03","sensor":"temperatura","valor":25.1,"ts":"2026-12-15T06:00:00-03:00"}
{"dispositivo":"aquario-03","sensor":"temperatura","valor":25.3,"ts":"2026-12-15T07:00:00-03:00"}
{"dispositivo":"aquario-03","sensor":"temperatura","valor":25.2,"ts":"2026-12-15T08:00:00-03:00"}
{"dispositivo":"aquario-03","sensor":"temperatura","valor":25.4,"ts":"2026-12-15T09:00:00-03:00"}
{"dispositivo":"aquario-03","sensor":"temperatura","valor":25.3,"ts":"2026-12-15T10:00:00-03:00"}
{"dispositivo":"aquario-03","sensor":"ph","valor":7.1,"ts":"2026-12-15T06:00:00-03:00"}
{"dispositivo":"aquario-03","sensor":"ph","valor":7.0,"ts":"2026-12-15T07:00:00-03:00"}
{"dispositivo":"rack-04","sensor":"temperatura","valor":22.0,"ts":"2026-12-15T06:00:00-03:00"}
{"dispositivo":"rack-04","sensor":"temperatura","valor":22.6,"ts":"2026-12-15T07:00:00-03:00"}
{"dispositivo":"rack-04","sensor":"temperatura","valor":23.4,"ts":"2026-12-15T08:00:00-03:00"}
{"dispositivo":"rack-04","sensor":"temperatura","valor":24.1,"ts":"2026-12-15T09:00:00-03:00"}
{"dispositivo":"rack-04","sensor":"temperatura","valor":24.8,"ts":"2026-12-15T10:00:00-03:00"}
{"dispositivo":"rack-04","sensor":"co2","valor":640,"ts":"2026-12-15T06:00:00-03:00"}
{"dispositivo":"rack-04","sensor":"co2","valor":705,"ts":"2026-12-15T07:00:00-03:00"}
{"dispositivo":"rack-04","sensor":"co2","valor":780,"ts":"2026-12-15T08:00:00-03:00"}
{"dispositivo":"rack-04","sensor":"co2","valor":845,"ts":"2026-12-15T09:00:00-03:00"}
{"dispositivo":"rack-04","sensor":"co2","valor":910,"ts":"2026-12-15T10:00:00-03:00"}
{"dispositivo":"garagem-99","sensor":"temperatura","valor":20,"ts":"2026-12-15T10:00:00-03:00"}
isto não é JSON
`

func relatorioDemo() Relatorio {
	reg, err := LerRegistro(registroDemo)
	if err != nil {
		panic(err) // demo embutida é válida por construção (teste cobre)
	}
	return Analisar(reg, leiturasDemo)
}
