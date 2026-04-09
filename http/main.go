package main

import (
	"fmt"
	"log"
	"os"

	"github.com/berrybytes/01cloud-support/docs"

	"github.com/berrybytes/01cloud-support/http/api/controllers"
	"github.com/joho/godotenv"
)

var server = controllers.Server{}

func Run() {
	port := fmt.Sprintf(":%v", os.Getenv("HTTP_SERVER_PORT"))
	server.Run(port)
}

// @title 01cloud-support
// @version 1.0.0
// @description 01cloud-support
// @termsOfService http://swagger.io/terms/
// @contact.name API Support
// @contact.email info@01cloud.com
// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html
// @BasePath /
func main() {
	err := godotenv.Load()
	docs.SwaggerInfo.Host = os.Getenv("TICKET_API")
	docs.SwaggerInfo.Schemes = []string{"http", "https"}
	if err != nil {
		log.Fatalf("Error getting env, mot coming through %v", err)
	}
	Run()
}
