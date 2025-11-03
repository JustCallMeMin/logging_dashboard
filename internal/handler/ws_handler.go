package handler

import (
	"net/http"
	"logging_dashboard/internal/service"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func (h *LogHandler) StreamLogs(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	filter := service.StreamFilter{
		Service: r.URL.Query().Get("service"),
		Level:   r.URL.Query().Get("level"),
	}

	client := h.streamer.RegisterClient(conn, filter)

	defer func() {
		h.streamer.UnregisterClient(client)
	}()

	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

