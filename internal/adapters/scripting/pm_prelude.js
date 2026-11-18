// Postman compatibility layer. It runs inside the script sandbox after Tapa is defined and maps
// the `pm` API (and the old `postman` / `tests` globals) onto Tapa. Everything Postman offers that
// TAPA cannot honour throws a clear error instead of silently doing nothing.
(function () {
  'use strict';

  var T = Tapa;
  var G = globalThis;

  function fail(message) {
    throw new Error(message);
  }

  function unsupported(what, hint) {
    return function () {
      fail(what + ' is not supported in TAPA scripts' + (hint ? ': ' + hint : '.'));
    };
  }

  function asText(v) {
    if (v === undefined || v === null) return '';
    if (typeof v === 'object') return JSON.stringify(v);
    return String(v);
  }

  // --- variables: Postman scopes all map onto the one TAPA variable set -----------------------
  function variableScope() {
    return {
      get: function (key) {
        var v = T.env.get(String(key));
        return v === '' ? undefined : v;
      },
      set: function (key, value) {
        T.env.set(String(key), asText(value));
      },
      unset: function (key) {
        T.env.unset(String(key));
      },
      has: function (key) {
        return T.env.has(String(key));
      },
      toObject: function () {
        return T.env.toObject();
      },
      replaceIn: function (text) {
        return T.env.replaceIn(String(text));
      },
      clear: unsupported('Clearing every variable'),
    };
  }

  // --- headers --------------------------------------------------------------------------------
  function headerList(read, write) {
    var list = {
      get: function (name) {
        var all = read();
        var wanted = String(name).toLowerCase();
        for (var key in all) {
          if (key.toLowerCase() === wanted) return all[key];
        }
        return undefined;
      },
      has: function (name) {
        return list.get(name) !== undefined;
      },
      toObject: function () {
        return read();
      },
      each: function (fn) {
        var all = read();
        for (var key in all) fn({ key: key, value: all[key] });
      },
    };
    if (write) {
      list.add = list.upsert = function (header) {
        if (typeof header === 'string') {
          var at = header.indexOf(':');
          write.set(header.slice(0, at).trim(), header.slice(at + 1).trim());
        } else {
          write.set(header.key, header.value);
        }
      };
      list.remove = function (name) {
        write.remove(String(name));
      };
    }
    return list;
  }

  // --- pm.request -----------------------------------------------------------------------------
  function requestObject(req) {
    function parts() {
      var url = req.url;
      var q = url.indexOf('?');
      var withoutQuery = q < 0 ? url : url.slice(0, q);
      var m = /^[a-zA-Z][a-zA-Z0-9+.-]*:\/\/([^/?#]*)(\/[^?#]*)?/.exec(withoutQuery);
      return {
        host: m ? m[1] : '',
        path: m && m[2] ? m[2] : '/',
        query: q < 0 ? '' : url.slice(q + 1),
      };
    }
    var url = {
      toString: function () {
        return req.url;
      },
      getHost: function () {
        return parts().host;
      },
      getPath: function () {
        return parts().path;
      },
      getQueryString: function () {
        return parts().query;
      },
      getPathWithQuery: function () {
        var p = parts();
        return p.path + (p.query ? '?' + p.query : '');
      },
      update: function (value) {
        req.setUrl(String(value));
      },
      addQueryParams: function (params) {
        (Array.isArray(params) ? params : [params]).forEach(function (p) {
          if (typeof p === 'string') {
            var eq = p.indexOf('=');
            req.setQueryParam(p.slice(0, eq), p.slice(eq + 1));
          } else {
            req.setQueryParam(p.key, p.value);
          }
        });
      },
      removeQueryParams: function (names) {
        (Array.isArray(names) ? names : [names]).forEach(function (n) {
          req.removeQueryParam(String(n));
        });
      },
    };
    return {
      get method() {
        return req.method;
      },
      set method(v) {
        req.setMethod(String(v));
      },
      url: url,
      headers: headerList(
        function () {
          return req.headers;
        },
        {
          set: function (k, v) {
            req.setHeader(k, v);
          },
          remove: function (k) {
            req.removeHeader(k);
          },
        },
      ),
      body: {
        get raw() {
          return req.body;
        },
        set raw(v) {
          req.setBody(String(v));
        },
        mode: 'raw',
        toString: function () {
          return req.body;
        },
      },
    };
  }

  // --- pm.response ----------------------------------------------------------------------------
  function responseObject(res, extra) {
    var headers = headerList(function () {
      return res.headers;
    });
    var is = function (test) {
      return function () {
        return test(res.status);
      };
    };
    var checks = {
      ok: is(function (s) { return s === 200; }),
      success: is(function (s) { return s >= 200 && s < 300; }),
      info: is(function (s) { return s >= 100 && s < 200; }),
      redirection: is(function (s) { return s >= 300 && s < 400; }),
      clientError: is(function (s) { return s >= 400 && s < 500; }),
      serverError: is(function (s) { return s >= 500 && s < 600; }),
      error: is(function (s) { return s >= 400 && s < 600; }),
      accepted: is(function (s) { return s === 202; }),
      badRequest: is(function (s) { return s === 400; }),
      unauthorized: is(function (s) { return s === 401; }),
      forbidden: is(function (s) { return s === 403; }),
      notFound: is(function (s) { return s === 404; }),
      rateLimited: is(function (s) { return s === 429; }),
    };
    var be = {};
    Object.keys(checks).forEach(function (name) {
      Object.defineProperty(be, name, {
        enumerable: true,
        get: function () {
          if (!checks[name]()) fail('expected response to be ' + name + ', got status ' + res.status);
          return true;
        },
      });
    });
    function contentTypeIs(fragment) {
      return function () {
        var type = headers.get('content-type') || '';
        if (type.toLowerCase().indexOf(fragment) < 0) {
          fail('expected a ' + fragment + ' response, got content-type "' + type + '"');
        }
        return true;
      };
    }
    ['json', 'html', 'xml'].forEach(function (kind) {
      Object.defineProperty(be, kind, { enumerable: true, get: contentTypeIs(kind) });
    });
    Object.defineProperty(be, 'withBody', {
      enumerable: true,
      get: function () {
        if (!res.body) fail('expected response to have a body');
        return true;
      },
    });

    function lookup(path) {
      var node = res.json();
      String(path)
        .replace(/\[(\w+)\]/g, '.$1')
        .split('.')
        .filter(Boolean)
        .forEach(function (key) {
          node = node === undefined || node === null ? undefined : node[key];
        });
      return node;
    }

    var have = {
      status: function (expected) {
        if (typeof expected === 'string') {
          if (String(res.statusText).toLowerCase().indexOf(expected.toLowerCase()) < 0) {
            fail('expected response to have status "' + expected + '", got "' + res.statusText + '"');
          }
        } else if (res.status !== expected) {
          fail('expected response to have status ' + expected + ', got ' + res.status);
        }
      },
      header: function (name, value) {
        var actual = headers.get(name);
        if (actual === undefined) fail('expected response to have header "' + name + '"');
        if (value !== undefined && actual !== value) {
          fail('expected header "' + name + '" to be "' + value + '", got "' + actual + '"');
        }
      },
      body: function (expected) {
        var ok = expected instanceof RegExp ? expected.test(res.body) : res.body === String(expected);
        if (!ok) fail('expected response body to match ' + String(expected));
      },
      jsonBody: function (path, value) {
        if (path === undefined) {
          res.json();
          return;
        }
        var actual = lookup(path);
        if (actual === undefined) fail('expected JSON body to have "' + path + '"');
        if (value !== undefined && JSON.stringify(actual) !== JSON.stringify(value)) {
          fail('expected "' + path + '" to be ' + JSON.stringify(value) + ', got ' + JSON.stringify(actual));
        }
      },
      jsonSchema: function (schema) {
        T.expect(res.json()).toMatchSchema(schema);
      },
    };

    var out = {
      code: res.status,
      status: res.statusText,
      responseTime: res.time,
      responseSize: res.size,
      headers: headers,
      json: function () {
        return res.json();
      },
      text: function () {
        return res.text();
      },
      to: { be: be, have: have },
    };
    if (extra) Object.keys(extra).forEach(function (k) { out[k] = extra[k]; });
    return out;
  }

  // --- pm.sendRequest -------------------------------------------------------------------------
  function sendOptions(input) {
    var opts = typeof input === 'string' ? { url: input } : input || {};
    var url = typeof opts.url === 'object' && opts.url ? opts.url.raw || String(opts.url) : opts.url;
    var headers = {};
    var list = opts.header || opts.headers;
    if (Array.isArray(list)) {
      list.forEach(function (h) { headers[h.key] = h.value; });
    } else if (list) {
      headers = list;
    }
    var body = '';
    if (opts.body) {
      var b = opts.body;
      if (typeof b === 'string') body = b;
      else if (b.mode === 'raw') body = b.raw || '';
      else if (b.mode === 'urlencoded') {
        body = (b.urlencoded || [])
          .map(function (p) { return encodeURIComponent(p.key) + '=' + encodeURIComponent(p.value); })
          .join('&');
        if (!headers['Content-Type']) headers['Content-Type'] = 'application/x-www-form-urlencoded';
      } else fail('pm.sendRequest supports raw and urlencoded bodies only');
    }
    return { url: url, method: opts.method || 'GET', headers: headers, body: body };
  }

  var pm = {
    environment: variableScope(),
    globals: variableScope(),
    collectionVariables: variableScope(),
    variables: variableScope(),
    expect: T.expect,
    info: {
      eventName: T.response ? 'test' : 'prerequest',
      requestName: '',
      requestId: '',
      iteration: 0,
      iterationCount: 1,
    },
    sendRequest: function (input, callback) {
      var response;
      try {
        response = T.sendRequest(sendOptions(input));
      } catch (error) {
        if (typeof callback === 'function') {
          callback(error, undefined);
          return;
        }
        throw error;
      }
      if (typeof callback === 'function') callback(null, responseObject(response));
    },
    execution: {
      setNextRequest: unsupported('setNextRequest', 'the collection runner always runs requests in order'),
    },
    cookies: {
      get: unsupported('pm.cookies', 'read the Set-Cookie header from the response instead'),
      has: unsupported('pm.cookies', 'read the Set-Cookie header from the response instead'),
    },
    visualizer: { set: unsupported('pm.visualizer') },
    vault: { get: unsupported('pm.vault', 'use an environment secret') },
  };
  pm.environment.name = '';

  if (T.request) pm.request = requestObject(T.request);
  if (T.test) {
    pm.test = function (name, fn) {
      T.test(name, fn);
    };
    pm.test.skip = function () {};
  }
  if (T.response) pm.response = responseObject(T.response);

  G.pm = pm;

  // --- the older globals many exported collections still use ---------------------------------
  G.postman = {
    setEnvironmentVariable: function (k, v) { T.env.set(String(k), asText(v)); },
    getEnvironmentVariable: function (k) { return pm.variables.get(k); },
    clearEnvironmentVariable: function (k) { T.env.unset(String(k)); },
    setGlobalVariable: function (k, v) { T.env.set(String(k), asText(v)); },
    getGlobalVariable: function (k) { return pm.variables.get(k); },
    clearGlobalVariable: function (k) { T.env.unset(String(k)); },
    setNextRequest: unsupported('setNextRequest', 'the collection runner always runs requests in order'),
    getResponseHeader: function (name) {
      return T.response ? responseObject(T.response).headers.get(name) : undefined;
    },
  };
  if (T.response) {
    G.responseBody = T.response.body;
    G.responseCode = { code: T.response.status, name: T.response.statusText };
    G.responseTime = T.response.time;
    G.responseHeaders = T.response.headers;
    G.tests = new Proxy(
      {},
      {
        set: function (target, name, value) {
          target[name] = value;
          T.test(String(name), function () {
            if (!value) fail('test "' + String(name) + '" was false');
          });
          return true;
        },
      },
    );
  }
  G.environment = pm.environment.toObject();
  G.globals = {};
  G.require = function (name) {
    fail(
      "require('" + name + "') is not available in the TAPA sandbox. Built in: Tapa.crypto, Tapa.encoding, Tapa.faker and Tapa.expect.",
    );
  };
})();
