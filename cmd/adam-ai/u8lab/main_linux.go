package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/engagementstore"
	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/evidencestore"
	"golang.org/x/sys/unix"
)

const base = "/tmp/adam-u8"

func main() {
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "Uso: sh scripts/adam-u8-lab.sh (sin argumentos)")
		os.Exit(2)
	}
	if err := operatorLab(); err != nil {
		fmt.Fprintln(os.Stderr, "U8:", err)
		os.Exit(1)
	}
}

func operatorLab() error {
	if err := isolated(); err != nil {
		return err
	}
	for _, fd := range []int{0, 1} {
		if _, err := unix.IoctlGetTermios(fd, unix.TCGETS); err != nil {
			return errors.New("se requiere una terminal del operador")
		}
	}
	home, work := base+"/home", base+"/workspace"
	store, err := engagementstore.New(base, home, work, home+"/.local/state")
	if err != nil {
		return err
	}
	ev, err := evidencestore.New(base, home, work, home+"/.local/share")
	if err != nil {
		return err
	}
	file, id, err := qualifiedCurl()
	if err != nil {
		return err
	}
	file.Close()
	now := time.Now().UTC()
	seed := syntheticEngagement(now)
	if err := store.Create(seed); err != nil {
		return fmt.Errorf("crear engagement sintético nuevo, sin sobrescribir: %w", err)
	}
	e, err := store.Get(seed.ID)
	if err != nil {
		return err
	}
	var nonce [12]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return err
	}
	r := fixedRequest("r-" + hex.EncodeToString(nonce[:]))
	f, err := serveFixture(http.HandlerFunc(fixtureResponse))
	if err != nil {
		return err
	}
	defer f.close()
	p, err := preview(e, r, id, time.Now())
	if err != nil {
		return err
	}
	fmt.Println("Proveedor compatible y disponible para ejecución controlada; aún no autorizado.")
	fmt.Printf("U8 · Lectura HTTP sintética (laboratorio del operador)\nEngagement %s · Task %s · solicitante %s (%s)\n%s → %s %s · %s · %s\nServicio privado sin red externa; sin redirecciones ni reintentos. %d bytes por canal, %d ms.\nSe conservarán stdout, stderr y resultado localmente. Una sola ejecución; aprobación válida durante 60 s.\n", r.Engagement, r.Task, r.Requester, r.Role, r.Capability, r.Provider, id.Version, r.Target, r.Operation, r.MaxBytes, r.TimeoutMillis)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, unix.SIGTERM)
	defer stop()
	decision := ask(ctx, p, r, id)
	if decision != "approve" {
		p.used = true
		fmt.Println("Solicitud cerrada. Ejecuciones de curl: 0.")
		return nil
	}
	if err := p.recordDecision(ev, work, r, time.Now()); err != nil {
		return fmt.Errorf("decisión no confirmada; curl no iniciado: %w", err)
	}
	e, err = store.Get(r.Engagement)
	if err != nil {
		return err
	}
	c, out, diag, err := f.execute(ctx, p, e, r, decision)
	if err != nil {
		return fmt.Errorf("rechazo antes de iniciar curl: %w", err)
	}
	record, err := saveCapture(ev, work, &c, out, diag)
	if err != nil {
		return fmt.Errorf("captura no verificable; no reintentar automáticamente; última referencia %q: %w", record.ID, err)
	}
	fmt.Printf("Resultado: %s · proceso iniciado: %t · HTTP %d\nEvidence: %s\nSHA-256 de stdout: %s\n", c.State, c.Started, c.HTTPStatus, record.ID, c.StdoutSHA256)
	if c.State != "complete" {
		return errors.New("resultado no satisfactorio; no se reintentó")
	}
	return nil
}

func ask(ctx context.Context, p *review, r request, id identity) string {
	token := "APROBAR " + r.ID
	fmt.Printf("Escriba %s, DETALLES o CANCELAR:\n", token)
	reader := bufio.NewReaderSize(os.Stdin, 256)
	timer := time.NewTimer(time.Until(p.expires))
	defer timer.Stop()
	for {
		input := make(chan string, 1)
		go func() {
			line, err := reader.ReadSlice('\n')
			if err != nil && err != io.EOF || len(line) == 0 || line[len(line)-1] != '\n' {
				input <- ""
				return
			}
			input <- strings.TrimSuffix(strings.TrimSuffix(string(line), "\n"), "\r")
		}()
		select {
		case <-ctx.Done():
			return "cancel"
		case <-timer.C:
			return "expired"
		case line := <-input:
			switch line {
			case token:
				return "approve"
			case "DETALLES":
				fmt.Printf("curl SHA-256 %s · %s/%s/%s · HTTP sobre socket Unix privado · huella de solicitud %s\nEscriba %s o CANCELAR:\n", id.Digest, id.OS, id.Arch, id.Distribution, p.subject, token)
			default:
				return "cancel"
			}
		}
	}
}
