package documental

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"serums/backend/internal/proceso"
)

const limiteLecturaS3 = 8 * 1024 * 1024

// ConfigS3 configura un bucket privado compatible con S3 (Cloudflare R2 o Backblaze B2).
type ConfigS3 struct {
	Endpoint        string
	Region          string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	Prefijo         string
	Cliente         *http.Client
	Reloj           func() time.Time
}

// AlmacenS3 implementa lectura y escritura de objetos cifrados usando AWS Signature Version 4
// en modo path-style, compatible con Cloudflare R2 y Backblaze B2.
type AlmacenS3 struct {
	endpoint *url.URL
	region   string
	bucket   string
	claveID  string
	secreto  string
	prefijo  string
	cliente  *http.Client
	reloj    func() time.Time
}

func NuevoAlmacenS3(cfg ConfigS3) (*AlmacenS3, error) {
	u, err := url.Parse(strings.TrimRight(strings.TrimSpace(cfg.Endpoint), "/"))
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, errors.New("endpoint S3 inválido")
	}
	region := strings.TrimSpace(cfg.Region)
	bucket := strings.Trim(strings.TrimSpace(cfg.Bucket), "/")
	claveID := strings.TrimSpace(cfg.AccessKeyID)
	secreto := strings.TrimSpace(cfg.SecretAccessKey)
	if region == "" || bucket == "" || claveID == "" || secreto == "" {
		return nil, errors.New("faltan parámetros obligatorios de almacenamiento S3")
	}
	prefijo := strings.Trim(strings.TrimSpace(cfg.Prefijo), "/")
	if prefijo != "" {
		prefijo += "/"
	}
	cliente := cfg.Cliente
	if cliente == nil {
		cliente = &http.Client{Timeout: 30 * time.Second}
	}
	reloj := cfg.Reloj
	if reloj == nil {
		reloj = time.Now
	}
	return &AlmacenS3{
		endpoint: u,
		region:   region,
		bucket:   bucket,
		claveID:  claveID,
		secreto:  secreto,
		prefijo:  prefijo,
		cliente:  cliente,
		reloj:    reloj,
	}, nil
}

// Identidad devuelve un identificador estable del destino para verificar que principal y réplica
// no apunten al mismo bucket y prefijo.
func (a *AlmacenS3) Identidad() string {
	return strings.ToLower(a.endpoint.Scheme + "://" + a.endpoint.Host + "/" + a.bucket + "/" + a.prefijo)
}

func (a *AlmacenS3) objetoURL(id string) *url.URL {
	u := *a.endpoint
	base := strings.TrimRight(u.Path, "/")
	u.Path = base + "/" + a.bucket + "/" + a.prefijo + id + ".bin"
	u.RawQuery = ""
	return &u
}

func (a *AlmacenS3) Poner(ctx context.Context, id string, b []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !proceso.EsUUID(id) {
		return errors.New("identificador de objeto inválido")
	}
	req, err := a.peticionFirmada(ctx, http.MethodPut, a.objetoURL(id), b)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	resp, err := a.cliente.Do(req)
	if err != nil {
		return fmt.Errorf("error enviando objeto S3: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("almacenamiento S3 rechazó escritura con estado %d", resp.StatusCode)
	}
	return nil
}

func (a *AlmacenS3) Leer(ctx context.Context, id string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !proceso.EsUUID(id) {
		return nil, errors.New("identificador de objeto inválido")
	}
	req, err := a.peticionFirmada(ctx, http.MethodGet, a.objetoURL(id), nil)
	if err != nil {
		return nil, err
	}
	resp, err := a.cliente.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error leyendo objeto S3: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("almacenamiento S3 devolvió estado %d al leer", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limiteLecturaS3+1))
	if err != nil {
		return nil, err
	}
	if len(b) > limiteLecturaS3 {
		return nil, errors.New("objeto S3 excede el tamaño permitido")
	}
	return b, nil
}

func (a *AlmacenS3) peticionFirmada(ctx context.Context, metodo string, u *url.URL, cuerpo []byte) (*http.Request, error) {
	var body io.Reader
	if len(cuerpo) > 0 {
		body = bytes.NewReader(cuerpo)
	}
	req, err := http.NewRequestWithContext(ctx, metodo, u.String(), body)
	if err != nil {
		return nil, err
	}
	if len(cuerpo) > 0 {
		req.ContentLength = int64(len(cuerpo))
	}
	ahora := a.reloj().UTC()
	amzDate := ahora.Format("20060102T150405Z")
	dateStamp := ahora.Format("20060102")
	payloadHash := sha256Hex(cuerpo)

	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("X-Amz-Content-Sha256", payloadHash)

	canonicalURI := u.EscapedPath()
	if canonicalURI == "" {
		canonicalURI = "/"
	}
	canonicalHeaders := fmt.Sprintf("host:%s\nx-amz-content-sha256:%s\nx-amz-date:%s\n", u.Host, payloadHash, amzDate)
	signedHeaders := "host;x-amz-content-sha256;x-amz-date"
	canonicalRequest := strings.Join([]string{
		metodo,
		canonicalURI,
		"",
		canonicalHeaders,
		signedHeaders,
		payloadHash,
	}, "\n")

	scope := fmt.Sprintf("%s/%s/s3/aws4_request", dateStamp, a.region)
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzDate,
		scope,
		sha256Hex([]byte(canonicalRequest)),
	}, "\n")

	kDate := hmacSHA256([]byte("AWS4"+a.secreto), dateStamp)
	kRegion := hmacSHA256(kDate, a.region)
	kService := hmacSHA256(kRegion, "s3")
	kSigning := hmacSHA256(kService, "aws4_request")
	firma := hex.EncodeToString(hmacSHA256(kSigning, stringToSign))

	auth := fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		a.claveID, scope, signedHeaders, firma)
	req.Header.Set("Authorization", auth)
	return req, nil
}

func sha256Hex(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func hmacSHA256(clave []byte, dato string) []byte {
	m := hmac.New(sha256.New, clave)
	_, _ = m.Write([]byte(dato))
	return m.Sum(nil)
}
