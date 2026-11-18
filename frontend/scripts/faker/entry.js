import { Faker, base, en, fa } from '@faker-js/faker';

import { iranModule } from './iran.js';

const LOCALES = { en: [en, base], fa: [fa, en, base] };

// Used by the Go side: one seedable instance per locale, with the Iran helpers attached.
globalThis.__faker = {
  locales: Object.keys(LOCALES),
  create(locale) {
    const defs = LOCALES[locale];
    if (!defs) throw new Error('unsupported faker locale: ' + locale);
    const f = new Faker({ locale: defs });
    f.iran = iranModule(f);
    return f;
  },
};
