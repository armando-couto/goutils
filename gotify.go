package goutils

import (
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// clienteGotify tem prazo: sem ele, um Gotify que aceita a conexão e não
// responde prendia para sempre quem só queria registrar um erro (FIX-16953).
var clienteGotify = &http.Client{Timeout: 5 * time.Second}

type MessageGotify struct {
	ServerURL string
	Token     string
	Priority  int
}

func (m MessageGotify) SendNotification(title, message string) {
	if m.ServerURL == "" && m.Token == "" {
		return
	}

	if title == "" || message == "" {
		return
	}

	form := url.Values{}
	form.Add("title", title)
	form.Add("message", message)
	form.Add("priority", fmt.Sprintf("%d", m.Priority))

	resp, err := clienteGotify.PostForm(fmt.Sprintf("%s/message?token=%s", m.ServerURL, m.Token), form)
	if err != nil {
		// Sem resposta (Gotify fora do ar): resp é nil e o resp.Body.Close()
		// abaixo derrubava o processo inteiro (FIX-17017). Só registra e volta.
		// O registro da falha não vai para o Gotify (nil): com ele fora do ar,
		// mandar de novo entrava em recursão sem fim (FIX-16953).
		CreateFileDay(Message{Error: "Falha ao enviar Notificação via Gotify: " + err.Error()}, nil)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		CreateFileDay(Message{Error: fmt.Sprintf("Não teve o Status OK do Gotify: %d", resp.StatusCode)}, nil)
	}
}

var MessageGotifyGlobal MessageGotify
