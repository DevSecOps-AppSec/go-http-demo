package main
import (
  "crypto/md5"
  "fmt"
  "io/ioutil"
  "net/http"
)
func main() {
  http.HandleFunc("/read", func(w http.ResponseWriter, r *http.Request) {
    file := r.URL.Query().Get("file")
    b, _ := ioutil.ReadFile("./data/" + file)
    fmt.Fprintf(w, "%x", md5.Sum(b))
  })
  http.ListenAndServe(":8080", nil)
}
