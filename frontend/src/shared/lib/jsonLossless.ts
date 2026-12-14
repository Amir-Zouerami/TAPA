/**
 * An integer literal too large for an IEEE double. The source text is kept so
 * ids such as `1234567890123456789` display and copy exactly as the server sent
 * them instead of being rounded by `JSON.parse`.
 */
export interface RawNumber {
  readonly raw: string;
}

export type LosslessJson =
  | string
  | number
  | boolean
  | null
  | RawNumber
  | LosslessJson[]
  | { [key: string]: LosslessJson };

/**
 * Type guard separating preserved big numbers from plain objects.
 */
export function isRawNumber(value: unknown): value is RawNumber {
  return (
    typeof value === 'object' &&
    value !== null &&
    Object.keys(value).length === 1 &&
    'raw' in value &&
    typeof value.raw === 'string'
  );
}

const NUMBER_TOKEN = /-?(?:0|[1-9]\d*)(?:\.\d+)?(?:[eE][+-]?\d+)?/y;

const ESCAPES: Record<string, string> = {
  '"': '"',
  '\\': '\\',
  '/': '/',
  b: '\b',
  f: '\f',
  n: '\n',
  r: '\r',
  t: '\t',
};

class Parser {
  private pos = 0;

  constructor(private readonly text: string) {}

  parseDocument(): LosslessJson {
    const value = this.parseValue();
    this.skipWhitespace();

    if (this.pos !== this.text.length) this.fail('Unexpected trailing data');

    return value;
  }

  private fail(message: string): never {
    throw new SyntaxError(`${message} at position ${String(this.pos)}`);
  }

  private skipWhitespace(): void {
    while (
      this.pos < this.text.length &&
      ' \t\n\r'.includes(this.text.charAt(this.pos))
    ) {
      this.pos += 1;
    }
  }

  private parseValue(): LosslessJson {
    this.skipWhitespace();
    const ch = this.text.charAt(this.pos);

    if (ch === '{') return this.parseObject();
    if (ch === '[') return this.parseArray();
    if (ch === '"') return this.parseString();
    if (this.text.startsWith('true', this.pos))
      return this.literal('true', true);
    if (this.text.startsWith('false', this.pos))
      return this.literal('false', false);
    if (this.text.startsWith('null', this.pos))
      return this.literal('null', null);

    return this.parseNumber();
  }

  private literal<T extends boolean | null>(word: string, value: T): T {
    this.pos += word.length;

    return value;
  }

  private parseNumber(): number | RawNumber {
    NUMBER_TOKEN.lastIndex = this.pos;
    const match = NUMBER_TOKEN.exec(this.text);

    if (!match) this.fail('Unexpected token');

    const raw = match[0];
    this.pos += raw.length;

    const isInteger = !/[.eE]/.test(raw);
    const asNumber = Number(raw);

    return isInteger && !Number.isSafeInteger(asNumber) ? { raw } : asNumber;
  }

  private parseString(): string {
    this.pos += 1;
    let out = '';

    for (;;) {
      if (this.pos >= this.text.length) this.fail('Unterminated string');

      const ch = this.text.charAt(this.pos);
      this.pos += 1;

      if (ch === '"') return out;

      if (ch !== '\\') {
        out += ch;
        continue;
      }

      const esc = this.text.charAt(this.pos);
      this.pos += 1;

      if (esc === 'u') {
        const hex = this.text.slice(this.pos, this.pos + 4);

        if (!/^[0-9a-fA-F]{4}$/.test(hex)) this.fail('Invalid unicode escape');

        out += String.fromCharCode(parseInt(hex, 16));
        this.pos += 4;
        continue;
      }

      const mapped = ESCAPES[esc];

      if (mapped === undefined) this.fail('Invalid escape');

      out += mapped;
    }
  }

  private parseArray(): LosslessJson[] {
    this.pos += 1;
    const items: LosslessJson[] = [];
    this.skipWhitespace();

    if (this.text.charAt(this.pos) === ']') {
      this.pos += 1;

      return items;
    }

    for (;;) {
      items.push(this.parseValue());
      this.skipWhitespace();
      const ch = this.text.charAt(this.pos);
      this.pos += 1;

      if (ch === ']') return items;
      if (ch !== ',') this.fail('Expected , or ]');
    }
  }

  private parseObject(): Record<string, LosslessJson> {
    this.pos += 1;
    const obj: Record<string, LosslessJson> = {};
    this.skipWhitespace();

    if (this.text.charAt(this.pos) === '}') {
      this.pos += 1;

      return obj;
    }

    for (;;) {
      this.skipWhitespace();

      if (this.text.charAt(this.pos) !== '"') this.fail('Expected string key');

      const key = this.parseString();
      this.skipWhitespace();

      if (this.text.charAt(this.pos) !== ':') this.fail('Expected :');

      this.pos += 1;
      Object.defineProperty(obj, key, {
        value: this.parseValue(),
        enumerable: true,
        writable: true,
        configurable: true,
      });
      this.skipWhitespace();
      const ch = this.text.charAt(this.pos);
      this.pos += 1;

      if (ch === '}') return obj;
      if (ch !== ',') this.fail('Expected , or }');
    }
  }
}

/**
 * Parses JSON like `JSON.parse` but keeps integers beyond 2^53 as `RawNumber`
 * so API-debugging views never show or copy a silently rounded id. Throws
 * `SyntaxError` on invalid input, mirroring `JSON.parse`.
 */
export function parseJsonLossless(text: string): LosslessJson {
  return new Parser(text).parseDocument();
}
