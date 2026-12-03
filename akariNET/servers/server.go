package servers

import (
	"crypto/subtle"
	"crypto/tls"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	ftpserver "github.com/fclairamb/ftpserverlib"
	"github.com/pin/tftp/v3"
	"github.com/spf13/afero"
)

const (
	staticDir = "./static"
	ftpUser   = "akari"
	ftpPass   = "advf543"
)

type driver struct{}

func (d *driver) GetSettings() (*ftpserver.Settings, error) {
	return &ftpserver.Settings{
		ListenAddr: ":21",
		PassiveTransferPortRange: &ftpserver.PortRange{
			Start: 50000,
			End:   50100,
		},
	}, nil
}

func (d *driver) ClientConnected(cc ftpserver.ClientContext) (string, error) {
	return "Bienvenido", nil
}

func (d *driver) ClientDisconnected(cc ftpserver.ClientContext) {}

func (d *driver) AuthUser(cc ftpserver.ClientContext, user, pass string) (ftpserver.ClientDriver, error) {
	userOK := subtle.ConstantTimeCompare([]byte(user), []byte(ftpUser))
	passOK := subtle.ConstantTimeCompare([]byte(pass), []byte(ftpPass))

	if userOK != 1 || passOK != 1 {
		return nil, errors.New("user o pass mal")
	}

	fs := afero.NewBasePathFs(afero.NewOsFs(), staticDir)
	return afero.NewReadOnlyFs(fs), nil
}

func (d *driver) GetTLSConfig() (*tls.Config, error) {
	return nil, errors.New("tls error")
}

func startFTP() {
	srv := ftpserver.NewFtpServer(&driver{})
	log.Println("server ftp: ON")
	log.Fatal(srv.ListenAndServe())
}

func tftpReadHandler(root *os.Root) func(string, io.ReaderFrom) error {
	return func(filename string, rf io.ReaderFrom) error {
		name := strings.TrimLeft(filename, "/")

		f, err := root.Open(name)
		if err != nil {
			log.Printf("tftp: rechazado %q: %v", filename, err)
			return err
		}
		defer f.Close()

		fi, err := f.Stat()
		if err != nil {
			return err
		}
		if fi.IsDir() {
			return errors.New("es un directorio")
		}

		if t, ok := rf.(tftp.OutgoingTransfer); ok {
			t.SetSize(fi.Size())
		}

		n, err := rf.ReadFrom(f)
		if err != nil {
			log.Printf("TFTP: error %q: %v", filename, err)
			return err
		}
		log.Printf("TFTP: se envio %q (%d bytes)", filename, n)
		return nil
	}
}

func startTFTP() {
	root, err := os.OpenRoot(staticDir)
	if err != nil {
		log.Fatal(err)
	}

	srv := tftp.NewServer(tftpReadHandler(root), nil)
	srv.SetTimeout(5 * time.Second)
	srv.EnableSinglePort()

	log.Println("server tftp: ON")
	log.Fatal(srv.ListenAndServe(":69"))
}

func startWeb() {
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir(staticDir)))

	srv := &http.Server{
		Addr:              ":80",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Println("serevr http: ON")
	log.Fatal(srv.ListenAndServe())
}

func main() {
	go startFTP()
	go startTFTP()
	startWeb()
}
