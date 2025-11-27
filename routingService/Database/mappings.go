package Database

import (
	utils "routing/utils"
)

func GetDbConn() {
	// Makes Connection MangoDB
}

func GetRoutingData() {
	// Once connection is successful, get all the routes form DB
}

func GetRoutingRule(method string, path string) (utils.RouteConfig, error) {
	//Change this to iterate over the List of Routes
	emptyList := utils.RouteConfig{}
	return emptyList, nil
}
