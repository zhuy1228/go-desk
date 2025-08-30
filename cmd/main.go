package main

import (
	"fmt"
	"go-desk/config"
	"go-desk/router"
	"log"
	"net/url"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

func main() {
	appConfig, err := config.LoadConfig()
	if err != nil {
		fmt.Println(err)
		fmt.Println("读取配置失败")
	}

	app := gin.Default()
	router.Init(app)
	u := url.URL{Scheme: "ws", Host: "127.0.0.1:6996", Path: "/ws"}
	log.Printf("connecting to %s", u.String())
	c, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		log.Fatal("dial:", err)
	}
	defer c.Close()
	t := "Hello"
	c.WriteMessage(websocket.TextMessage, []byte(t))
	app.Run(":" + strconv.Itoa(appConfig.Port))
}
