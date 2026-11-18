// Iran-specific generators that @faker-js/faker does not have. Every function takes the faker
// instance so that seeding the instance makes these reproducible too.

const digit = (f, min = 0, max = 9) => f.number.int({ min, max });
const digits = (f, n, min = 0, max = 9) => {
  let out = '';
  for (let i = 0; i < n; i++) out += digit(f, min, max);
  return out;
};
const pick = (f, list) => list[f.number.int({ min: 0, max: list.length - 1 })];

/** Iranian national ID (کد ملی): 10 digits, the last is a checksum, never all digits equal. */
export function nationalId(f) {
  for (;;) {
    const body = digits(f, 9);
    if (/^(\d)\1{8}$/.test(body)) continue;
    let sum = 0;
    for (let i = 0; i < 9; i++) sum += Number(body[i]) * (10 - i);
    const r = sum % 11;
    const check = r < 2 ? r : 11 - r;
    const id = body + String(check);
    if (/^(\d)\1{9}$/.test(id)) continue;
    return id;
  }
}

const MOBILE_PREFIXES = [
  '910', '911', '912', '913', '914', '915', '916', '917', '918', '919', // Hamrah-e Aval
  '990', '991', '992', '993', '994', // Hamrah-e Aval (new range)
  '901', '902', '903', '930', '933', '935', '936', '937', '938', '939', // Irancell
  '920', '921', '922', // Rightel
];

/** Iranian mobile number: 09xxxxxxxxx, or +989xxxxxxxxx with { international: true }. */
export function mobile(f, options) {
  const opts = options ?? {};
  const rest = pick(f, MOBILE_PREFIXES) + digits(f, 7);
  return opts.international ? '+98' + rest : '0' + rest;
}

const AREA_CODES = ['21', '26', '31', '41', '51', '71', '86', '61', '81', '13', '34', '35', '44', '45', '56'];

/** Iranian landline: 0 + area code + 8 digits, e.g. 02112345678. */
export function landline(f, options) {
  const opts = options ?? {};
  const rest = pick(f, AREA_CODES) + digit(f, 2, 9) + digits(f, 7);
  return opts.international ? '+98' + rest : '0' + rest;
}

/** Iranian postal code: 10 digits following the official digit rules. */
export function postalCode(f) {
  const allowed = [1, 3, 4, 5, 6, 7, 8, 9];
  for (;;) {
    let code = '';
    for (let i = 0; i < 4; i++) code += pick(f, allowed);
    if (/^(\d)\1{3}$/.test(code)) continue;
    code += pick(f, [1, 3, 4, 6, 7, 8, 9]);
    for (let i = 0; i < 5; i++) code += pick(f, [0, 1, 3, 4, 5, 6, 7, 8, 9]);
    return code;
  }
}

const luhnCheckDigit = (body) => {
  let sum = 0;
  for (let i = 0; i < body.length; i++) {
    let d = Number(body[body.length - 1 - i]);
    if (i % 2 === 0) {
      d *= 2;
      if (d > 9) d -= 9;
    }
    sum += d;
  }
  return String((10 - (sum % 10)) % 10);
};

const BANK_BINS = [
  '603799', // Melli
  '610433', // Mellat
  '589210', // Sepah
  '627353', // Tejarat
  '622106', // Parsian
  '627412', // Eghtesad Novin
  '603770', // Keshavarzi
  '639607', // Sarmayeh
  '621986', // Saman
  '502229', // Pasargad
];

/** 16-digit bank card number with a valid Luhn check digit and a real Iranian bank prefix. */
export function bankCard(f) {
  const body = pick(f, BANK_BINS) + digits(f, 9);
  return body + luhnCheckDigit(body);
}

const mod97 = (numeric) => {
  let rem = 0;
  for (let i = 0; i < numeric.length; i += 7) {
    rem = Number(String(rem) + numeric.slice(i, i + 7)) % 97;
  }
  return rem;
};

/** Sheba / IBAN: IR + 2 check digits + 22 digits, valid under ISO 13616 (mod 97). */
export function sheba(f) {
  const bban = digits(f, 22);
  // "IR" is 18 27, then the 00 placeholder for the check digits.
  const check = 98 - mod97(bban + '182700');
  return 'IR' + String(check).padStart(2, '0') + bban;
}

const PERSIAN_DIGITS = '۰۱۲۳۴۵۶۷۸۹';

/** Replaces 0-9 with Persian digits (۰-۹). */
export function toPersianDigits(value) {
  if (value === undefined || value === null) return '';
  return String(value).replace(/[0-9]/g, (d) => PERSIAN_DIGITS[Number(d)]);
}

export const iranModule = (f) => ({
  nationalId: () => nationalId(f),
  mobile: (options) => mobile(f, options),
  landline: (options) => landline(f, options),
  postalCode: () => postalCode(f),
  bankCard: () => bankCard(f),
  sheba: () => sheba(f),
  toPersianDigits: (value) => toPersianDigits(value),
});
