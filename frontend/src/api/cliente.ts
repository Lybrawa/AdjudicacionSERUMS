import type { components } from './schema';

export type Problema = components['schemas']['Problema'];

export const BASE_API = '/api/v1';

/** Error de la API con el Problema del contrato (RFC 9457). */
export class ErrorApi extends Error {
  readonly status: number;
  readonly problema: Problema;
  readonly reintentarEn?: number;

  constructor(status: number, problema: Problema, reintentarEn?: number) {
    super(mensajeDe(status, problema, reintentarEn));
    this.status = status;
    this.problema = problema;
    this.reintentarEn = reintentarEn;
  }

  get codigo(): string | undefined {
    return this.problema.codigo;
  }
}

function mensajeDe(status: number, p: Problema, reintentarEn?: number): string {
  if (status === 429) {
    const s = reintentarEn ?? 1;
    return `Hizo demasiadas peticiones seguidas. Espere ${s} ${s === 1 ? 'segundo' : 'segundos'} y vuelva a intentarlo.`;
  }
  return p.detail ?? p.title ?? 'Ocurrió un error inesperado.';
}

let tokenCsrf: string | null = null;

let alCerrarseLaSesion: ((codigo?: string) => void) | null = null;

/** Registra qué hacer cuando una petición recibe 401: la sesión se cerró (p. ej. por inactividad,
 *  RNF-22) y hay que volver a la pantalla de inicio de sesión. */
export function fijarAlCerrarseLaSesion(fn: ((codigo?: string) => void) | null): void {
  alCerrarseLaSesion = fn;
}

/** Guarda el token CSRF que entrega GET /me en la cabecera X-CSRF-Token. */
export function fijarTokenCsrf(token: string | null): void {
  tokenCsrf = token;
}

export function nuevaClaveIdempotencia(): string {
  return crypto.randomUUID();
}

export interface OpcionesPeticion {
  metodo?: 'GET' | 'POST' | 'PUT' | 'DELETE';
  cuerpo?: unknown;
  binario?: Blob;
  /** Para subir archivos: se envía tal cual, sin Content-Type JSON. */
  formulario?: FormData;
  /** Versión del proceso vista por el usuario (If-Match, R-09). */
  version?: number;
  soloCrear?: boolean;
  recibirVersion?: (version: number) => void;
  /** Clave de idempotencia; si no se da, se genera una por operación. */
  claveIdempotencia?: string;
  consulta?: Record<string, string | number | undefined>;
  senal?: AbortSignal;
}

async function leerProblema(r: Response): Promise<Problema> {
  try {
    return (await r.json()) as Problema;
  } catch {
    return { type: 'about:blank', title: r.statusText, status: r.status };
  }
}

/** Petición a la API: incluye la cookie de sesión, el token CSRF y la clave de idempotencia. */
export async function peticion<T>(ruta: string, op: OpcionesPeticion = {}): Promise<T> {
  const metodo = op.metodo ?? 'GET';
  const cabeceras: Record<string, string> = { Accept: 'application/json' };
  let cuerpo: BodyInit | undefined;
  if (op.formulario) {
    cuerpo = op.formulario;
  } else if (op.binario) {
    cabeceras['Content-Type'] = 'application/pdf';
    cuerpo = op.binario;
  } else if (op.cuerpo !== undefined) {
    cabeceras['Content-Type'] = 'application/json';
    cuerpo = JSON.stringify(op.cuerpo);
  }
  if (metodo !== 'GET') {
    if (tokenCsrf) cabeceras['X-CSRF-Token'] = tokenCsrf;
    if (metodo === 'POST' || metodo === 'PUT') {
      cabeceras['Idempotency-Key'] = op.claveIdempotencia ?? nuevaClaveIdempotencia();
    }
  }
  if (op.version !== undefined) cabeceras['If-Match'] = `"${op.version}"`;

  if (op.soloCrear) cabeceras['If-None-Match'] = '*';

  let url = BASE_API + ruta;
  if (op.consulta) {
    const q = new URLSearchParams();
    for (const [k, v] of Object.entries(op.consulta)) if (v !== undefined) q.set(k, String(v));
    const s = q.toString();
    if (s) url += `?${s}`;
  }

  const r = await fetch(url, {
    method: metodo,
    headers: cabeceras,
    body: cuerpo,
    credentials: 'include',
    signal: op.senal,
  });
  const csrf = r.headers.get('X-CSRF-Token');
  if (csrf) fijarTokenCsrf(csrf);
  if (!r.ok) {
    const retry = Number(r.headers.get('Retry-After'));
    const error = new ErrorApi(r.status, await leerProblema(r), Number.isFinite(retry) && retry > 0 ? retry : undefined);
    if (r.status === 401 && ruta !== '/me') alCerrarseLaSesion?.(error.codigo);
    throw error;
  }
  const version = r.headers.get('ETag')?.match(/^"(\d+)"$/);
  if (version) op.recibirVersion?.(Number(version[1]));
  if (r.status === 204) return undefined as T;
  const tipo = r.headers.get('Content-Type') ?? '';
  if (tipo.includes('json')) return (await r.json()) as T;
  return (await r.blob()) as T;
}

/** URL para descargar un archivo (reporte, archivo original o documento) con la cookie de sesión. */
export function urlDescarga(ruta: string): string {
  return BASE_API + ruta;
}
