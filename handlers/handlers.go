package handlers

import (
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// helloHandlerという名前でハンドラを定義
func HelloHandler(w http.ResponseWriter, req *http.Request) {
	// ハンドラの処理内容
	// もし、reqの中のMethodフィールドがGETなら
	io.WriteString(w, "Hello, World!\n")
	http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
}

func PostArticleHandler(w http.ResponseWriter, req *http.Request) {
	io.WriteString(w, "Post Article...\n")
}

func ArticleListHandler(w http.ResponseWriter, req *http.Request) {
	queryMap := req.URL.Query()

	var page int
	if p, ok := queryMap["page"]; ok && len(p) > 0 {
		var err error
		page,err = strconv.Atoi(p[0])
		if err != nil {
			http.Error(w, "Invalid query parameter", http.StatusBadRequest)
			return
		}
	} else {
		page = 1
	}

	resString := fmt.Sprintf("Article List (Page %d)\n", page)

	io.WriteString(w, resString)
}

func ArticleDetaleHandler(w http.ResponseWriter, req *http.Request) {
	articleID , err := strconv.Atoi(mux.Vars(req)["id"])
	if err != nil {
		http.Error(w , "Invalid query parameter", http.StatusBadRequest)
	}
	resString := fmt.Sprintf("Article No.%d\n", articleID)
	io.WriteString(w, resString)
}

func PostNiceHandler(w http.ResponseWriter, req *http.Request) {
	io.WriteString(w, "Posting Nice...\n")
}

func PostCommentHandler(w http.ResponseWriter, req *http.Request) {
	io.WriteString(w, "Posting Comment...\n")
}
