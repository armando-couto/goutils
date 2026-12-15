package goutils

import (
	"net"
	"os"
	"testing"
	"time"
)

// FIX-17017: com o Gotify fora do ar o http.PostForm devolve erro e resp nil;
// o resp.Body.Close() entrava em pânico e derrubava o serviço que só queria
// registrar um erro.
func TestSendNotificationComGotifyForaDoArNaoEntraEmPanico(t *testing.T) {
	// Uma porta local que ninguém escuta: a conexão é recusada na hora.
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	endereco := l.Addr().String()
	l.Close()

	// O log do dia é criado na pasta corrente.
	anterior, _ := os.Getwd()
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(anterior)

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("SendNotification entrou em pânico com o Gotify fora do ar: %v", r)
		}
	}()
	MessageGotify{ServerURL: "http://" + endereco, Token: "t", Priority: 5}.SendNotification("titulo", "mensagem")
}

// FIX-16953: a falha do Gotify era registrada mandando de novo para o Gotify.
// Com o MessageGotifyGlobal apontando para o servidor fora do ar (como em
// produção), isso virava recursão sem fim e derrubava o serviço.
func TestSendNotificationComGotifyGlobalForaDoArNaoEntraEmRecursao(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	endereco := l.Addr().String()
	l.Close()

	anterior, _ := os.Getwd()
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(anterior)

	global := MessageGotifyGlobal
	MessageGotifyGlobal = MessageGotify{ServerURL: "http://" + endereco, Token: "t", Priority: 5}
	defer func() { MessageGotifyGlobal = global }()

	CreateFileDay(Message{File: "teste", Error: "erro qualquer"}, &MessageGotifyGlobal)
}

// FIX-16953: um Gotify que aceita a conexão e não responde não pode prender quem
// registra o erro.
func TestSendNotificationTemPrazo(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			defer c.Close() // aceita e fica calado
		}
	}()

	anterior, _ := os.Getwd()
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(anterior)

	prazo := clienteGotify.Timeout
	clienteGotify.Timeout = 300 * time.Millisecond
	defer func() { clienteGotify.Timeout = prazo }()

	inicio := time.Now()
	MessageGotify{ServerURL: "http://" + l.Addr().String(), Token: "t"}.SendNotification("titulo", "mensagem")
	if d := time.Since(inicio); d > 3*time.Second {
		t.Fatalf("SendNotification esperou %s com o Gotify calado", d)
	}
}
