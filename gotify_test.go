package goutils

import (
	"net"
	"os"
	"testing"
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
