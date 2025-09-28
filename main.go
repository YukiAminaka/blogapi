package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/YukiAminaka/blogapi/handlers"
	"github.com/gorilla/mux"
)

func main() {
	type Comment struct {
		CommentID int       `json:"comment_id"`
		ArticleID int       `json:"article_id"`
		Message   string    `json:"message"`
		CreatedAt time.Time `json:"created_at"`
	}

	type Article struct {
		ID          int       `json:"article_id"`
		Title       string    `json:"title"`
		Contents    string    `json:"contents"`
		UserName    string    `json:"user_name"`
		NiceNum     int       `json:"nice"`
		CommentList []Comment `json:"comments"`
		CreatedAt   time.Time `json:"created_at"`
	}

	comment1 := Comment{
		CommentID: 1,
		ArticleID: 1,
		Message:   "Great article!",
		CreatedAt: time.Now(),
	}

	comment2 := Comment{
		CommentID: 2,
		ArticleID: 1,
		Message:   "Thanks for sharing!",
		CreatedAt: time.Now(),
	}

	article := Article{
		ID:          1,
		Title:       "My First Blog Post",
		Contents:    "This is the content of my first blog post.",
		UserName:    "YukiAminaka",
		NiceNum:     10,
		CommentList: []Comment{comment1, comment2},
		CreatedAt:   time.Now(),
	}

	jsonData, err := json.Marshal(article)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("%s/n", jsonData)

	r := mux.NewRouter()

	// 定義したhelloHandlerを使うように登録
	r.HandleFunc("/hello", handlers.HelloHandler).Methods(http.MethodGet)
	r.HandleFunc("/article", handlers.PostArticleHandler).Methods(http.MethodPost)
	r.HandleFunc("/article/list", handlers.ArticleListHandler).Methods(http.MethodGet)
	r.HandleFunc("/article/{id:[0-9]+}", handlers.ArticleDetaleHandler).Methods(http.MethodGet)
	r.HandleFunc("/article//nice", handlers.PostNiceHandler).Methods(http.MethodPost)
	r.HandleFunc("/article/comment", handlers.PostCommentHandler).Methods(http.MethodPost)

	log.Println("server start ato 8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
