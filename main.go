package main

import (
	"fmt"
	rabbit "learngo/rabbitmq"
	"learngo/scrapper"
	"net/http"
	"os"
	"strings"

	"github.com/labstack/echo/v4"
)

const fileName string = "jobs.csv"

func main() {
	//scrapper.Scrape("python")

	// RabbitMQ consumer를 고루틴으로 실행
	go rabbit.StartRabbitMQConsumer()

	e := echo.New()
	e.GET("/", handleHome)
	e.POST("/search", handleScrape)
	e.Start(":1323")
}

func handleHome(c echo.Context) error {
	return c.File("home.html")
}

func handleSearch(c echo.Context) error {
	keyword := c.FormValue("keyword")
	fmt.Println(keyword)
	return c.String(http.StatusOK, "Search "+keyword+" completed")
}

func handleScrape(c echo.Context) error {
	defer os.Remove(fileName)
	term := strings.ToLower(scrapper.CleanString(c.FormValue("keyword")))
	scrapper.Scrape(term)
	return c.Attachment(fileName, fileName)
}
