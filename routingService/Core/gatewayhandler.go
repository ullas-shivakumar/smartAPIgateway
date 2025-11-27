package Core

import (
	"log"
	"net/http"
	auth "routing/Authorization"
	db "routing/Database"
	utils "routing/utils"
)

var client = &http.Client{}

func GatewayHandler(w http.ResponseWriter, req *http.Request) {
	method := req.Method
	path := req.URL.Path

	log.Println("Incoming:", method, path)

	route, routeErr := db.GetRoutingRule(method, path)
	if routeErr != nil {
		http.Error(w, "Route Not Found", http.StatusNotFound)
	}

	if route.Auth.Enabled {
		authResp , authErr := auth.Authorizer(req)
		if authResp.OK == false {
			log.Println("Authorization Error:",authErr)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
	}

	newRequest, reqTransErr := utils.TransformRequest(req, route)
	if reqTransErr != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
	}
	backendResp, intErr := client.Do(newRequest)
	if intErr != nil {
		http.Error(w, "Esystem Error while doing Backend Call", http.StatusInternalServerError)
	}
	utils.HandleBackendResponse(w, backendResp)
}
