package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const endereco = "127.0.0.1:4430"

func servir() error {
	fmt.Println("ARA 443 · Forja acesa em http://" + endereco + " (só nesta máquina; Ctrl+C apaga o fogo)")
	return http.ListenAndServe(endereco, novoHandler())
}

func novoHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			if r.Method != http.MethodGet {
				erroJSON(w, http.StatusMethodNotAllowed, "método não permitido aqui; use GET")
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, paginaForja)
		case "/api/demo":
			if r.Method != http.MethodGet {
				erroJSON(w, http.StatusMethodNotAllowed, "método não permitido aqui; use GET")
				return
			}
			res, err := Gerar(SchemaDemo())
			if err != nil {
				erroJSON(w, http.StatusInternalServerError, err.Error())
				return
			}
			escreverJSON(w, http.StatusOK, map[string]any{"schema": SchemaDemo(), "resultado": res})
		case "/api/gerar":
			if r.Method != http.MethodPost {
				erroJSON(w, http.StatusMethodNotAllowed, "método não permitido aqui; use POST")
				return
			}
			var schema Schema
			if err := decodificar(w, r, &schema); err != nil {
				erroJSON(w, http.StatusBadRequest, "schema ilegível: "+err.Error())
				return
			}
			res, err := Gerar(schema)
			if err != nil {
				erroJSON(w, http.StatusBadRequest, err.Error())
				return
			}
			escreverJSON(w, http.StatusOK, map[string]any{"schema": schema, "resultado": res})
		case "/api/validar":
			if r.Method != http.MethodPost {
				erroJSON(w, http.StatusMethodNotAllowed, "método não permitido aqui; use POST")
				return
			}
			var pedido struct {
				Schema Schema                      `json:"schema"`
				Dados  map[string][]map[string]any `json:"dados"`
			}
			if err := decodificar(w, r, &pedido); err != nil {
				erroJSON(w, http.StatusBadRequest, "pedido ilegível: "+err.Error())
				return
			}
			if err := ValidarSchema(pedido.Schema); err != nil {
				erroJSON(w, http.StatusBadRequest, err.Error())
				return
			}
			problemas := ValidarDados(pedido.Schema, pedido.Dados)
			escreverJSON(w, http.StatusOK, map[string]any{
				"valido": len(problemas) == 0, "problemas": problemas,
			})
		case "/api/saude":
			if r.Method != http.MethodGet {
				erroJSON(w, http.StatusMethodNotAllowed, "método não permitido aqui; use GET")
				return
			}
			escreverJSON(w, http.StatusOK, map[string]any{"ok": true, "ferramenta": "ara443-forja", "endereco": endereco})
		default:
			erroJSON(w, http.StatusNotFound, "nada forjado neste caminho: "+r.URL.Path)
		}
	})
}

func decodificar(w http.ResponseWriter, r *http.Request, destino any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(destino)
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, mensagem string) {
	escreverJSON(w, status, map[string]any{"erro": mensagem})
}
