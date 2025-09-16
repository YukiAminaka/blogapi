package main

import (
	"log"
	"net/http"

	"github.com/YukiAminaka/blogapi/handlers"
)

func main() {
	// 定義したhelloHandlerを使うように登録
	http.HandleFunc("/hello", handlers.HelloHandler)
	http.HandleFunc("/article", handlers.PostArticleHandler)
	http.HandleFunc("/article/list", handlers.ArticleListHandler)
	http.HandleFunc("/article/1", handlers.ArticleDetaleHandler)
	http.HandleFunc("/article//nice", handlers.PostNiceHandler)
	http.HandleFunc("/article/comment", handlers.PostCommentHandler)

	log.Println("server start ato 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
