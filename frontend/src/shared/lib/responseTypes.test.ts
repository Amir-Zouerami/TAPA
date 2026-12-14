import { it, vi, expect, describe } from 'vitest';

import {
  getResponseBodyType,
  setResponseBodyType,
  subscribeResponseBodyType,
  DEFAULT_RESPONSE_BODY_TYPE,
} from './responseTypes';

describe('response body type', () => {
  it('starts as any, tells listeners about changes once, and can be reset', () => {
    const seen = vi.fn();
    const stop = subscribeResponseBodyType(seen);

    expect(getResponseBodyType()).toBe(DEFAULT_RESPONSE_BODY_TYPE);

    setResponseBodyType('type TapaResponseBody = { id: string };');
    setResponseBodyType('type TapaResponseBody = { id: string };');
    expect(seen).toHaveBeenCalledTimes(1);
    expect(getResponseBodyType()).toContain('id: string');

    setResponseBodyType(null);
    expect(getResponseBodyType()).toBe(DEFAULT_RESPONSE_BODY_TYPE);
    expect(seen).toHaveBeenCalledTimes(2);

    stop();
    setResponseBodyType('type TapaResponseBody = number;');
    expect(seen).toHaveBeenCalledTimes(2);
    setResponseBodyType(null);
  });
});
