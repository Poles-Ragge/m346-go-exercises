package main

import (
	"fmt"
	"net/http"
	"strconv"
	"mux"
)


type Address struct {
    Street string `json:"street"`
    Number uint   `json:"number"`
    Zip    uint   `json:"zip"`
    City   string `json:"city"`
}

mux.HandleFunc("POST /address", func(w http.ResponseWriter, r *http.Request) {
    var address Address
    defer r.Body.Close()
    data, err := io.ReadAll(r.Body)
    if err != nil {
        w.WriteHeader(http.StatusBadRequest)
        return
    }
    if err := json.Unmarshal(data, &address); err != nil {
        w.WriteHeader(http.StatusBadRequest)
        return
    }
    addresses = append(addresses, address)
    w.WriteHeader(http.StatusCreated)