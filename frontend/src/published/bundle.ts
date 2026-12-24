// Shared by the exporter, which runs in Node, and the page. So it imports nothing.

/** A report as it is stored. Its names and ranked rows live in the pool, because many reports repeat them. */
export type Packed = {
  names: number;
  data: Record<string, unknown>;
  ranked?: [row: number, rank: number | null][];
};

/** A calendar month with dated games, in the publisher's time zone. Its reports are stored under its first and last day. */
export type PublishedMonth = { from: string; to: string; games: number };

export type Bundle = {
  published_at: string;
  /** By squad, newest first. */
  months: Record<string, PublishedMonth[]>;
  pool: unknown[];
  reports: Record<string, Packed>;
  /** Every other answer, as the API gave it. Lists are whole. */
  answers: Record<string, unknown>;
};

const defaults: Record<string, string> = {
  size: "4",
  metric: "win_rate",
  bucket: "game",
  by: "player",
};
const ignored = ["limit", "offset", "tz"]; // weeks begin in the time zone of whoever published

/** One spelling for requests with the same answer. */
export function canon(path: string) {
  const url = new URL(path, "http://x");
  const kept = [...url.searchParams].filter(
    ([key, value]) =>
      value !== "" && !ignored.includes(key) && defaults[key] !== value,
  );
  const query = new URLSearchParams(kept.sort(([a], [b]) => (a < b ? -1 : 1)));
  return url.pathname + (kept.length > 0 ? `?${query}` : "");
}

/** Where the best lineups of four players are stored. The order of the players does not change the answer. */
export const recommendKey = (squad: string, preset: string, ids: string[]) =>
  `${squad}/optimiser/recommend?preset=${preset}&players=${[...ids].sort().join()}`;

// The file is public, so guessing must be slow. A file sealed with another count cannot be opened.
const iterations = 2_000_000;
const saltSize = 16;
const ivSize = 12;

async function keyFrom(password: string, salt: Uint8Array<ArrayBuffer>) {
  const secret = await crypto.subtle.importKey(
    "raw",
    new TextEncoder().encode(password),
    "PBKDF2",
    false,
    ["deriveKey"],
  );
  return crypto.subtle.deriveKey(
    { name: "PBKDF2", hash: "SHA-256", salt, iterations },
    secret,
    { name: "AES-GCM", length: 256 },
    false,
    ["encrypt", "decrypt"],
  );
}

async function through(
  data: Uint8Array<ArrayBuffer>,
  stream: CompressionStream | DecompressionStream,
) {
  const writer = stream.writable.getWriter();
  const written = writer.write(data).then(() => writer.close());
  const [out] = await Promise.all([
    new Response(stream.readable).arrayBuffer(),
    written,
  ]);
  return out;
}

/** Compresses and encrypts. The result is salt, iv and ciphertext. */
export async function seal(bundle: Bundle, password: string) {
  const salt = crypto.getRandomValues(new Uint8Array(saltSize));
  const iv = crypto.getRandomValues(new Uint8Array(ivSize));
  const zipped = await through(
    new TextEncoder().encode(JSON.stringify(bundle)),
    new CompressionStream("gzip"),
  );
  const secret = await crypto.subtle.encrypt(
    { name: "AES-GCM", iv },
    await keyFrom(password, salt),
    zipped,
  );
  return new Uint8Array([...salt, ...iv, ...new Uint8Array(secret)]);
}

/** The bundle, or null when the password is wrong or the file is damaged. */
export async function unseal(file: ArrayBuffer, password: string) {
  const salt = new Uint8Array(file.slice(0, saltSize));
  const iv = new Uint8Array(file.slice(saltSize, saltSize + ivSize));
  const key = await keyFrom(password, salt);
  let zipped: ArrayBuffer;
  try {
    zipped = await crypto.subtle.decrypt(
      { name: "AES-GCM", iv },
      key,
      file.slice(saltSize + ivSize),
    );
  } catch {
    return null;
  }
  const text = await through(
    new Uint8Array(zipped),
    new DecompressionStream("gzip"),
  );
  return JSON.parse(new TextDecoder().decode(text)) as Bundle;
}
