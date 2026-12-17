package documental

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"serums/backend/internal/proceso"
)

type AlmacenLocal struct{ dir string }

func NuevoAlmacenLocal(ruta string) (AlmacenLocal, error) {
	if ruta == "" {
		return AlmacenLocal{}, errors.New("falta el directorio de la copia")
	}
	dir, err := filepath.Abs(ruta)
	if err != nil {
		return AlmacenLocal{}, err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return AlmacenLocal{}, err
	}
	dir, err = filepath.EvalSymlinks(dir)
	return AlmacenLocal{dir}, err
}
func (a AlmacenLocal) Directorio() string { return a.dir }

func (a AlmacenLocal) Poner(ctx context.Context, id string, b []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !proceso.EsUUID(id) {
		return errors.New("identificador de objeto inválido")
	}
	f, err := os.CreateTemp(a.dir, ".subida-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, err = f.Write(b); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(a.dir, id+".bin"))
}

func (a AlmacenLocal) Leer(ctx context.Context, id string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !proceso.EsUUID(id) {
		return nil, errors.New("identificador de objeto inválido")
	}
	raiz, err := os.OpenRoot(a.dir)
	if err != nil {
		return nil, err
	}
	defer raiz.Close()
	return raiz.ReadFile(id + ".bin")
}
