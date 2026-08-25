package server

import (
	"net/http"

	"stefan-fr/internal/stefan"
)

type lambdaRequest struct {
	Ste float64 `json:"Ste"`
}

type frontRequest struct {
	C       float64 `json:"c"`
	L       float64 `json:"L"`
	K       float64 `json:"k"`
	Alpha   float64 `json:"alpha"`
	TWall   float64 `json:"T_w"`
	TFreeze float64 `json:"T_f"`
	T       float64 `json:"t"`
}

func lambdaHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	var req lambdaRequest
	if !readJSON(w, r, &req) {
		return
	}
	result, err := stefan.Lambda(req.Ste)
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func frontHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	var req frontRequest
	if !readJSON(w, r, &req) {
		return
	}
	in := stefan.Input{
		Materials: stefan.Materials{Cp: req.C, L: req.L, K: req.K, Alpha: req.Alpha},
		TWall:     req.TWall, TFreeze: req.TFreeze, T: req.T,
	}
	result, err := stefan.Evaluate(in)
	if err != nil {
		writeValidationOutcome(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func versionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, "GET")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"name": "stefan-fr", "version": "1.0.0"})
}
