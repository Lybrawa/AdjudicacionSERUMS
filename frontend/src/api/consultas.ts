import { QueryClient, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { ErrorApi, fijarAlCerrarseLaSesion, peticion, type OpcionesPeticion } from './cliente';
import type { components } from './schema';

export type Usuario = components['schemas']['Usuario'];
export type Rol = Usuario['roles'][number];

export const clienteConsultas = new QueryClient({
  defaultOptions: {
    queries: {
      retry: (n, e) => !(e instanceof ErrorApi && e.status < 500) && n < 2,
      staleTime: 10_000,
      refetchOnWindowFocus: false,
    },
  },
});

let motivoCierre: string | undefined;

/** Motivo por el que se cerró la sesión durante el uso (p. ej. SESION_EXPIRADA), si lo hubo. */
export function motivoCierreSesion(): string | undefined {
  return motivoCierre;
}

// Un 401 en cualquier petición vuelve a comprobar /me, que muestra la pantalla de inicio de sesión.
fijarAlCerrarseLaSesion((codigo) => {
  motivoCierre = codigo;
  void clienteConsultas.invalidateQueries({ queryKey: ['me'] });
});

export function useUsuario() {
  return useQuery({
    queryKey: ['me'],
    queryFn: () => peticion<Usuario>('/me'),
    retry: false,
  });
}

/** Consulta GET genérica sobre una ruta del contrato. */
export function useConsulta<T>(clave: readonly unknown[], ruta: string | null, op?: OpcionesPeticion) {
  return useQuery({
    // Sin ruta la consulta queda desactivada con una clave propia: si compartiera la clave con otra
    // activa, al invalidarla React Query podría usar esta función y pedir una ruta vacía.
    queryKey: ruta === null ? ['inactiva', ...clave] : clave,
    queryFn: ({ signal }) => peticion<T>(ruta!, { ...op, senal: signal }),
    enabled: ruta !== null,
  });
}

/** Operación que cambia estado; al terminar invalida las consultas indicadas. */
export function useOperacion<E, S>(
  fn: (entrada: E) => Promise<S>,
  invalidar: readonly (readonly unknown[])[] = [],
) {
  const qc = useQueryClient();
  return useMutation<S, ErrorApi, E>({
    mutationFn: fn,
    onSettled: async () => {
      await Promise.all(invalidar.map((k) => qc.invalidateQueries({ queryKey: k })));
    },
  });
}

export function tieneRol(u: Usuario | undefined, ...roles: Rol[]): boolean {
  return !!u && u.roles.some((r) => roles.includes(r));
}
