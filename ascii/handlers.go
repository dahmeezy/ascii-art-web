package main

import (
	"html/template"
	"net/http"
	"os"
	"strings"
)

type Data struct {
	Input  string
	Banner string
	Result string
	Error string
}

func homeHandler(w http.ResponseWriter, r *http.Request) {

	tmpl, err := template.ParseFiles("template/landingpage.html")
	if err != nil {
		http.Error(w, "500 - internal Template server error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}

func makeAsciiHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("template/index.html")
	if err != nil {
		http.Error(w, "500 - Internal Template server error", http.StatusInternalServerError)
		return
	}
	// load template
	tmpl.Execute(w, Data{})
}


func asciiHandler(w http.ResponseWriter, r *http.Request) {
	// check if the correct method is used
	if r.Method != "POST" {
		http.Error(w, "400 Use GET -Bad Request", http.StatusBadRequest)
		return
	}
	tmpl, err := template.ParseFiles("template/index.html")
	if err != nil {
		http.Error(w, "500 - internal server error", http.StatusInternalServerError)
		return
	}
	// store values passed
	input := r.FormValue("str")
	banner := r.FormValue("banner")

	// check for empty input
	if input == "" {
		http.Error(w, "400 Empty String - Bad Request", http.StatusBadRequest)
		
		return
	}
	// check if correct banner is selected MVP
	if banner != "standard" && banner != "shadow" && banner != "thinkertoy" {
		http.Error(w, "400 Wrong Banner - Bad Request", http.StatusBadRequest)
		return
	}

	// check if banner exists
	_, e := os.Stat("banners/" + banner + ".txt")
	if e != nil {
		http.Error(w, "404 - Banner File Not Found", http.StatusNotFound)
		return
	}

	// get the ascii values of chars passed and check if its something our banners can displAY
	
	input = strings.ReplaceAll(input, "\r\n", "\n")
	input = strings.ReplaceAll(input, "\r", "\n")
	in := []byte(input)
	for _, c := range in {
		if (c < 32 || c > 126) && c != 10 {
			http.Error(w, "400 - Bad Request", http.StatusBadRequest)
			return
		}

	}
	// Call ascii func and store
	result := Ascii(input, banner)

	// fill template with correct values and render
	tmpl.Execute(w, Data{Result: result, Input: input, Banner: banner})

}

