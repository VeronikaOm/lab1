package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

type OilResult struct {
	H, C, S, O, V, A, Q float64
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
	<title>Калькулятор мазуту</title>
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
		h2 { text-align: center; color: #d63384; }
		input { width: 100%; padding: 8px; margin: 5px 0 10px 0; border: 1px solid #f8bbd0; border-radius: 8px; background: #fff; }
		button { width: 100%; padding: 10px; background: #ff69b4; color: white; border: none; border-radius: 10px; font-size: 16px; cursor: pointer; transition: 0.3s; }
		button:hover { background: #e0559f; }
		.result { background: #ffe4ec; padding: 15px; border-radius: 10px; margin-top: 15px; }
		p { margin: 5px 0; }
	</style>
</head>
<body>
<div class="container">
	<h2>Калькулятор мазуту (Завдання 2)</h2>
	<form method="POST">
		H: <input name="H">
		C: <input name="C">
		S: <input name="S">
		O: <input name="O">
		W: <input name="W">
		A: <input name="A">
		V: <input name="V">
		Q: <input name="Q">
		<button type="submit">Розрахувати</button>
	</form>

	{{if .}}
	<div class="result">
		<h3>Результат:</h3>
		<p>Склад робочої маси мазуту становитиме:</p>
		<p>HР ={{printf "%.2f" .H}}% | CР ={{printf "%.2f" .C}}% | SР ={{printf "%.2f" .S}}% | OР ={{printf "%.2f" .O}}%</p>
		<p>VР={{printf "%.2f" .V}} мг/кг | AР ={{printf "%.2f" .A}}%</p>
		<p>Нижча теплота згоряння мазуту: {{printf "%.2f" .Q}} МДж/кг</p>
	</div>
	{{end}}
</div>
</body>
</html>
`))

	var result *OilResult
	if r.Method == http.MethodPost {
		H := parseFloat(r, "H")
		C := parseFloat(r, "C")
		S := parseFloat(r, "S")
		O := parseFloat(r, "O")
		W := parseFloat(r, "W")
		A := parseFloat(r, "A")
		V := parseFloat(r, "V")
		Q := parseFloat(r, "Q")

		factor := (100 - W - A) / 100     // для H, C, S, O
		factorWA := (100 - W) / 100       // для V та A

		result = &OilResult{
			H: H * factor,
			C: C * factor,
			S: S * factor,
			O: O * factor,
			A: A * factorWA,
			V: V * factorWA,
			Q: Q * factor, // нижча теплота згоряння
		}
	}

	tmpl.Execute(w, result)
}

func main() {
	http.HandleFunc("/", handler)
	fmt.Println("Сервер запущено на http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}