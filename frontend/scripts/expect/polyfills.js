// The embedded script engine (goja) is not a browser or Node, so a few globals that the
// assertion library touches while it loads are missing. These stand-ins are all it needs.
const g = globalThis;

if (typeof g.EventTarget === 'undefined') {
  g.EventTarget = class EventTarget {
    constructor() {
      this.listeners = {};
    }
    addEventListener(type, fn) {
      (this.listeners[type] = this.listeners[type] || []).push(fn);
    }
    removeEventListener(type, fn) {
      this.listeners[type] = (this.listeners[type] || []).filter((f) => f !== fn);
    }
    dispatchEvent(event) {
      (this.listeners[event.type] || []).forEach((fn) => fn(event));
      return true;
    }
  };
}

if (typeof g.Event === 'undefined') {
  g.Event = class Event {
    constructor(type) {
      this.type = type;
    }
  };
}

if (typeof g.WeakRef === 'undefined') {
  g.WeakRef = class WeakRef {
    constructor(value) {
      this.value = value;
    }
    deref() {
      return this.value;
    }
  };
}

if (typeof g.FinalizationRegistry === 'undefined') {
  g.FinalizationRegistry = class FinalizationRegistry {
    register() {}
    unregister() {}
  };
}
