package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

type Result struct {
	Krs, Krg float64

	Hs, Cs, Ss, Ns, Os, As float64
	Hg, Cg, Sg, Ng, Og     float64

	Qr, Qd, Qdaf float64
}

func parseFloat(r *http.Request, key string) float64 {
	val, _ := strconv.ParseFloat(r.FormValue(key), 64)
	return val
}

func handler(w http.ResponseWriter, r *http.Request) {

	tmpl := template.Must(template.New("page").Parse(`
<!DOCTYPE html>
<html>
<head>
	<title>Fuel Calculator</title>
	<style>
		body {
			font-family: Arial, sans-serif;
			background: linear-gradient(135deg, #ffe4ec, #ffd6e7);
			margin: 0;
			padding: 0;
		}

		.container {
			max-width: 500px;
			margin: 50px auto;
			background: #fff0f6;
			padding: 25px;
			border-radius: 15px;
			box-shadow: 0 8px 20px rgba(0,0,0,0.1);
		}

		h2 {
			text-align: center;
			color: #d63384;
		}

		h3, h4 {
			color: #c2185b;
		}

		input {
			width: 100%;
			padding: 8px;
			margin: 5px 0 10px 0;
			border: 1px solid #f8bbd0;
			border-radius: 8px;
			background: #fff;
		}

		button {
			width: 100%;
			padding: 10px;
			background: #ff69b4;
			color: white;
			border: none;
			border-radius: 10px;
			font-size: 16px;
			cursor: pointer;
			transition: 0.3s;
		}

		button:hover {
			background: #e0559f;
		}

		.result {
			background: #ffe4ec;
			padding: 15px;
			border-radius: 10px;
			margin-top: 15px;
		}

		p {
			margin: 5px 0;
		}
	</style>
</head>

<body>

<div class="container">
	<h2>Калькулятор палива</h2>

	<form method="POST">
		HP: <input name="HP">
		CP: <input name="CP">
		SP: <input name="SP">
		NP: <input name="NP">
		OP: <input name="OP">
		WP: <input name="WP">
		AP: <input name="AP">

		<button type="submit">Розрахувати</button>
	</form>

	{{if .}}
	<div class="result">
		<h3>Результати:</h3>

		<p>Коеф. переходу від робочої до сухої маси становить: {{printf "%.2f" .Krs}}</p>
		<p>Коеф. переходу від робочої до горючої маси становить: {{printf "%.2f" .Krg}}</p>

		<h4>Суха маса:</h4>
		<p>H={{printf "%.2f" .Hs}} | 
		   C={{printf "%.2f" .Cs}} | 
		   S={{printf "%.2f" .Ss}} | 
		   N={{printf "%.2f" .Ns}} | 
		   O={{printf "%.2f" .Os}} | 
		   A={{printf "%.2f" .As}}</p>

		<h4>Горюча маса:</h4>
		<p>H={{printf "%.2f" .Hg}} | 
		   C={{printf "%.2f" .Cg}} | 
		   S={{printf "%.2f" .Sg}} | 
		   N={{printf "%.2f" .Ng}} | 
		   O={{printf "%.2f" .Og}}</p>

		<h4>Нижча теплота згоряння:</h4>
		<p>Qр = {{printf "%.4f" .Qr}} МДж/кг</p>
		<p>Qd = {{printf "%.4f" .Qd}} МДж/кг</p>
		<p>Qdaf = {{printf "%.4f" .Qdaf}} МДж/кг</p>
	</div>
	{{end}}

</div>

</body>
</html>
`))

	if r.Method == "POST" {

		HP := parseFloat(r, "HP")
		CP := parseFloat(r, "CP")
		SP := parseFloat(r, "SP")
		NP := parseFloat(r, "NP")
		OP := parseFloat(r, "OP")
		WP := parseFloat(r, "WP")
		AP := parseFloat(r, "AP")

		// Коефіцієнти
		Krs := 100 / (100 - WP)
		Krg := 100 / (100 - WP - AP)

		Qph := (339*CP + 1030*HP - 108.8*(OP-SP) - 25*WP) // кДж/кг
		Qr := Qph / 1000                                  // МДж/кг

		Qd := (Qr + 0.025*WP) * Krs
		Qdaf := (Qr + 0.025*WP) * Krg

		result := Result{
			Krs: Krs,
			Krg: Krg,

			Hs: HP * Krs,
			Cs: CP * Krs,
			Ss: SP * Krs,
			Ns: NP * Krs,
			Os: OP * Krs,
			As: AP * Krs,

			Hg: HP * Krg,
			Cg: CP * Krg,
			Sg: SP * Krg,
			Ng: NP * Krg,
			Og: OP * Krg,

			Qr:   Qr,
			Qd:   Qd,
			Qdaf: Qdaf,
		}

		tmpl.Execute(w, result)
		return
	}

	tmpl.Execute(w, nil)
}

func main() {
	http.HandleFunc("/", handler)
	fmt.Println("Сервер: http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
