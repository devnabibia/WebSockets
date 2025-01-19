var upgrader = websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool {
       origin := r.Header.Get("Origin")
       return origin == "<http://yourdomain.com>"
    },
}