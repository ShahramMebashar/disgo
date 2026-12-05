(function() {

// \0rolldown/runtime.js
	var __create = Object.create;
	var __defProp$1 = Object.defineProperty;
	var __getOwnPropDesc = Object.getOwnPropertyDescriptor;
	var __getOwnPropNames = Object.getOwnPropertyNames;
	var __getProtoOf = Object.getPrototypeOf;
	var __hasOwnProp = Object.prototype.hasOwnProperty;
	var __commonJSMin = (cb, mod) => () => (mod || (cb((mod = { exports: {} }).exports, mod, mod.exports), cb = null), mod.exports);
	var __exportAll$1 = (all, no_symbols) => {
		let target = {};
		for (var name in all) {
			__defProp$1(target, name, {
				get: all[name],
				enumerable: true
			});
		}
		if (!no_symbols) {
			__defProp$1(target, Symbol.toStringTag, { value: "Module" });
		}
		return target;
	};
	var __copyProps = (to, from, except, desc) => {
		if (from && typeof from === "object" || typeof from === "function") {
			for (var keys = __getOwnPropNames(from), i = 0, n = keys.length, key; i < n; i++) {
				key = keys[i];
				if (!__hasOwnProp.call(to, key) && key !== except) {
					__defProp$1(to, key, {
						get: ((k) => from[k]).bind(null, key),
						enumerable: !(desc = __getOwnPropDesc(from, key)) || desc.enumerable
					});
				}
			}
		}
		return to;
	};
	var __toESM = (mod, isNodeMode, target) => (target = mod != null ? __create(__getProtoOf(mod)) : {}, __copyProps(isNodeMode || !mod || !mod.__esModule || !__hasOwnProp.call(mod, "default") ? __defProp$1(target, "default", {
		value: mod,
		enumerable: true
	}) : target, mod));

// ../discourse/app/loader.js
	function dict() {
		let obj = Object.create(null);
		obj["__"] = void 0;
		delete obj["__"];
		return obj;
	}
	globalThis.requirejs = globalThis.require = globalThis.requireModule = function(id) {
		let pending = [];
		let mod = findModule(id, "(require)", pending);
		for (let i = pending.length - 1; i >= 0; i--) pending[i].exports();
		return mod.module.exports;
	};
	globalThis.loader = {
		noConflict: function(aliases) {},
		makeDefaultExport: true
	};
	let registry = dict();
	dict();
	let uuid = 0;
	function unsupportedModule(length) {
		throw new Error("an unsupported module was defined, expected `define(id, deps, module)` instead got: `" + length + "` arguments to define`");
	}
	let defaultDeps = [
		"require",
		"exports",
		"module"
	];
	function Module(id, deps, callback, alias) {
		this.uuid = uuid++;
		this.id = id;
		this.deps = !deps.length && callback.length ? defaultDeps : deps;
		this.module = { exports: {} };
		this.callback = callback;
		this.hasExportsAsDep = false;
		this.isAlias = alias;
		this.reified = new Array(deps.length);
		this.state = "new";
	}
	Module.prototype.makeDefaultExport = function() {
		let exports = this.module.exports;
		if (exports !== null && (typeof exports === "object" || typeof exports === "function") && exports["default"] === void 0 && Object.isExtensible(exports)) exports["default"] = exports;
	};
	Module.prototype.exports = function() {
		if (this.state === "finalized" || this.state === "reifying") return this.module.exports;
		if (globalThis.loader.wrapModules) this.callback = globalThis.loader.wrapModules(this.id, this.callback);
		this.reify();
		let result = this.callback.apply(this, this.reified);
		this.reified.length = 0;
		this.state = "finalized";
		if (!(this.hasExportsAsDep && result === void 0)) this.module.exports = result;
		if (globalThis.loader.makeDefaultExport) this.makeDefaultExport();
		return this.module.exports;
	};
	Module.prototype.unsee = function() {
		this.state = "new";
		this.module = { exports: {} };
	};
	Module.prototype.reify = function() {
		if (this.state === "reified") return;
		this.state = "reifying";
		try {
			this.reified = this._reify();
			this.state = "reified";
		} finally {
			if (this.state === "reifying") this.state = "errored";
		}
	};
	Module.prototype._reify = function() {
		let reified = this.reified.slice();
		for (let i = 0; i < reified.length; i++) {
			let mod = reified[i];
			reified[i] = mod.exports ? mod.exports : mod.module.exports();
		}
		return reified;
	};
	Module.prototype.findDeps = function(pending) {
		if (this.state !== "new") return;
		this.state = "pending";
		let deps = this.deps;
		for (let i = 0; i < deps.length; i++) {
			let dep = deps[i];
			let entry = this.reified[i] = {
				exports: void 0,
				module: void 0
			};
			if (dep === "exports") {
				this.hasExportsAsDep = true;
				entry.exports = this.module.exports;
			} else if (dep === "require") entry.exports = this.makeRequire();
			else if (dep === "module") entry.exports = this.module;
			else entry.module = findModule(resolve(dep, this.id), this.id, pending);
		}
	};
	Module.prototype.makeRequire = function() {
		let id = this.id;
		let r = function(dep) {
			return globalThis.require(resolve(dep, id));
		};
		r["default"] = r;
		r.moduleId = id;
		r.has = function(dep) {
			return has(resolve(dep, id));
		};
		return r;
	};
	globalThis.define = function(id, deps, callback) {
		let module = registry[id];
		if (module && module.state !== "new") return;
		if (arguments.length < 2) unsupportedModule(arguments.length);
		if (!Array.isArray(deps)) {
			callback = deps;
			deps = [];
		}
		if (callback instanceof Alias) registry[id] = new Module(callback.id, deps, callback, true);
		else registry[id] = new Module(id, deps, callback, false);
	};
	globalThis.define.exports = function(name, defaultExport) {
		let module = registry[name];
		if (module && module.state !== "new") return;
		module = new Module(name, [], noop, null);
		module.module.exports = defaultExport;
		module.state = "finalized";
		registry[name] = module;
		return module;
	};
	function noop() {}
	function Alias(id) {
		this.id = id;
	}
	globalThis.define.alias = function(id, target) {
		if (arguments.length === 2) return globalThis.define(target, new Alias(id));
		return new Alias(id);
	};
	function missingModule(id, referrer) {
		throw new Error("Could not find module `" + id + "` imported from `" + referrer + "`");
	}
	function findModule(id, referrer, pending) {
		let mod = registry[id] || registry[id + "/index"];
		while (mod && mod.isAlias) mod = registry[mod.id] || registry[mod.id + "/index"];
		if (!mod) missingModule(id, referrer);
		if (pending && mod.state !== "pending" && mod.state !== "finalized") {
			mod.findDeps(pending);
			pending.push(mod);
		}
		return mod;
	}
	function resolve(child, id) {
		if (child.charAt(0) !== ".") return child;
		let parts = child.split("/");
		let parentBase = id.split("/").slice(0, -1);
		for (let i = 0, l = parts.length; i < l; i++) {
			let part = parts[i];
			if (part === "..") {
				if (parentBase.length === 0) throw new Error("Cannot access parent module of root");
				parentBase.pop();
			} else if (part === ".") continue;
			else parentBase.push(part);
		}
		return parentBase.join("/");
	}
	function has(id) {
		return !!(registry[id] || registry[id + "/index"]);
	}
	globalThis.requirejs.entries = globalThis.requirejs._eak_seen = registry;
	globalThis.requirejs.has = has;
	globalThis.requirejs.unsee = function(id) {
		findModule(id, "(unsee)", false).unsee();
	};
	globalThis.requirejs.clear = function() {
		globalThis.requirejs.entries = globalThis.requirejs._eak_seen = registry = dict();
		dict();
	};
	requirejs.clear();

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/is-callable.js
	var require_is_callable = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var documentAll = typeof document == "object" && document.all;
		module.exports = typeof documentAll == "undefined" && documentAll !== void 0 ? function(argument) {
			return typeof argument == "function" || argument === documentAll;
		} : function(argument) {
			return typeof argument == "function";
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/fails.js
	var require_fails = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		module.exports = function(exec) {
			try {
				return !!exec();
			} catch (error) {
				return true;
			}
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/descriptors.js
	var require_descriptors = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var fails = require_fails();
		module.exports = !fails(function() {
			return Object.defineProperty({}, 1, { get: function() {
				return 7;
			} })[1] !== 7;
		});
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/global-this.js
	var require_global_this = /* @__PURE__ */ __commonJSMin(((exports, module, this$1) => {
		var check = function(it) {
			return it && it.Math === Math && it;
		};
		module.exports = check(typeof globalThis == "object" && globalThis) || check(typeof window == "object" && window) || check(typeof self == "object" && self) || check(typeof global == "object" && global) || check(typeof this$1 == "object" && this$1) || (function() {
			return this;
		})() || Function("return this")();
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/is-object.js
	var require_is_object = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var isCallable = require_is_callable();
		module.exports = function(it) {
			return typeof it == "object" ? it !== null : isCallable(it);
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/document-create-element.js
	var require_document_create_element = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var globalThis = require_global_this();
		var isObject = require_is_object();
		var document = globalThis.document;
		var EXISTS = isObject(document) && isObject(document.createElement);
		module.exports = function(it) {
			return EXISTS ? document.createElement(it) : {};
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/ie8-dom-define.js
	var require_ie8_dom_define = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var DESCRIPTORS = require_descriptors();
		var fails = require_fails();
		var createElement = require_document_create_element();
		module.exports = !DESCRIPTORS && !fails(function() {
			return Object.defineProperty(createElement("div"), "a", { get: function() {
				return 7;
			} }).a !== 7;
		});
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/v8-prototype-define-bug.js
	var require_v8_prototype_define_bug = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var DESCRIPTORS = require_descriptors();
		var fails = require_fails();
		module.exports = DESCRIPTORS && fails(function() {
			return Object.defineProperty(function() {}, "prototype", {
				value: 42,
				writable: false
			}).prototype !== 42;
		});
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/an-object.js
	var require_an_object = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var isObject = require_is_object();
		var $String = String;
		var $TypeError = TypeError;
		module.exports = function(argument) {
			if (isObject(argument)) return argument;
			throw new $TypeError($String(argument) + " is not an object");
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/function-bind-native.js
	var require_function_bind_native = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var fails = require_fails();
		module.exports = !fails(function() {
			var test = function() {}.bind();
			return typeof test != "function" || test.hasOwnProperty("prototype");
		});
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/function-call.js
	var require_function_call = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var NATIVE_BIND = require_function_bind_native();
		var call = Function.prototype.call;
		module.exports = NATIVE_BIND ? call.bind(call) : function() {
			return call.apply(call, arguments);
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/get-built-in.js
	var require_get_built_in = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var globalThis = require_global_this();
		var isCallable = require_is_callable();
		var aFunction = function(argument) {
			return isCallable(argument) ? argument : void 0;
		};
		module.exports = function(namespace, method) {
			return arguments.length < 2 ? aFunction(globalThis[namespace]) : globalThis[namespace] && globalThis[namespace][method];
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/function-uncurry-this.js
	var require_function_uncurry_this = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var NATIVE_BIND = require_function_bind_native();
		var FunctionPrototype = Function.prototype;
		var call = FunctionPrototype.call;
		var uncurryThisWithBind = NATIVE_BIND && FunctionPrototype.bind.bind(call, call);
		module.exports = NATIVE_BIND ? uncurryThisWithBind : function(fn) {
			return function() {
				return call.apply(fn, arguments);
			};
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/object-is-prototype-of.js
	var require_object_is_prototype_of = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var uncurryThis = require_function_uncurry_this();
		module.exports = uncurryThis({}.isPrototypeOf);
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/environment-user-agent.js
	var require_environment_user_agent = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var navigator = require_global_this().navigator;
		var userAgent = navigator && navigator.userAgent;
		module.exports = userAgent ? String(userAgent) : "";
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/environment-v8-version.js
	var require_environment_v8_version = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var globalThis = require_global_this();
		var userAgent = require_environment_user_agent();
		var process = globalThis.process;
		var Deno = globalThis.Deno;
		var versions = process && process.versions || Deno && Deno.version;
		var v8 = versions && versions.v8;
		var match;
		var version;
		if (v8) {
			match = v8.split(".");
			version = match[0] > 0 && match[0] < 4 ? 1 : +(match[0] + match[1]);
		}
		if (!version && userAgent) {
			match = userAgent.match(/Edge\/(\d+)/);
			if (!match || match[1] >= 74) {
				match = userAgent.match(/Chrome\/(\d+)/);
				if (match) version = +match[1];
			}
		}
		module.exports = version;
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/symbol-constructor-detection.js
	var require_symbol_constructor_detection = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var V8_VERSION = require_environment_v8_version();
		var fails = require_fails();
		var $String = require_global_this().String;
		module.exports = !!Object.getOwnPropertySymbols && !fails(function() {
			var symbol = Symbol("symbol detection");
			return !$String(symbol) || !(Object(symbol) instanceof Symbol) || !Symbol.sham && V8_VERSION && V8_VERSION < 41;
		});
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/use-symbol-as-uid.js
	var require_use_symbol_as_uid = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var NATIVE_SYMBOL = require_symbol_constructor_detection();
		module.exports = NATIVE_SYMBOL && !Symbol.sham && typeof Symbol.iterator == "symbol";
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/is-symbol.js
	var require_is_symbol = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var getBuiltIn = require_get_built_in();
		var isCallable = require_is_callable();
		var isPrototypeOf = require_object_is_prototype_of();
		var USE_SYMBOL_AS_UID = require_use_symbol_as_uid();
		var $Object = Object;
		module.exports = USE_SYMBOL_AS_UID ? function(it) {
			return typeof it == "symbol";
		} : function(it) {
			var $Symbol = getBuiltIn("Symbol");
			return isCallable($Symbol) && isPrototypeOf($Symbol.prototype, $Object(it));
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/try-to-string.js
	var require_try_to_string = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var $String = String;
		module.exports = function(argument) {
			try {
				return $String(argument);
			} catch (error) {
				return "Object";
			}
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/a-callable.js
	var require_a_callable = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var isCallable = require_is_callable();
		var tryToString = require_try_to_string();
		var $TypeError = TypeError;
		module.exports = function(argument) {
			if (isCallable(argument)) return argument;
			throw new $TypeError(tryToString(argument) + " is not a function");
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/is-null-or-undefined.js
	var require_is_null_or_undefined = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		module.exports = function(it) {
			return it === null || it === void 0;
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/get-method.js
	var require_get_method = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var aCallable = require_a_callable();
		var isNullOrUndefined = require_is_null_or_undefined();
		module.exports = function(V, P) {
			var func = V[P];
			return isNullOrUndefined(func) ? void 0 : aCallable(func);
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/ordinary-to-primitive.js
	var require_ordinary_to_primitive = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var call = require_function_call();
		var isCallable = require_is_callable();
		var isObject = require_is_object();
		var $TypeError = TypeError;
		module.exports = function(input, pref) {
			var fn, val;
			if (pref === "string" && isCallable(fn = input.toString) && !isObject(val = call(fn, input))) return val;
			if (isCallable(fn = input.valueOf) && !isObject(val = call(fn, input))) return val;
			if (pref !== "string" && isCallable(fn = input.toString) && !isObject(val = call(fn, input))) return val;
			throw new $TypeError("Can't convert object to primitive value");
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/is-pure.js
	var require_is_pure = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		module.exports = false;
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/define-global-property.js
	var require_define_global_property = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var globalThis = require_global_this();
		var defineProperty = Object.defineProperty;
		module.exports = function(key, value) {
			try {
				defineProperty(globalThis, key, {
					value,
					configurable: true,
					writable: true
				});
			} catch (error) {
				globalThis[key] = value;
			}
			return value;
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/shared-store.js
	var require_shared_store = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var IS_PURE = require_is_pure();
		var globalThis = require_global_this();
		var defineGlobalProperty = require_define_global_property();
		var SHARED = "__core-js_shared__";
		var store = module.exports = globalThis[SHARED] || defineGlobalProperty(SHARED, {});
		(store.versions || (store.versions = [])).push({
			version: "3.51.0",
			mode: IS_PURE ? "pure" : "global",
			copyright: "© 2013–2025 Denis Pushkarev (zloirock.ru), 2025–2026 CoreJS Company (core-js.io). All rights reserved.",
			license: "https://github.com/zloirock/core-js/blob/v3.51.0/LICENSE",
			source: "https://github.com/zloirock/core-js"
		});
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/shared.js
	var require_shared = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var store = require_shared_store();
		var create = Object.create || Object;
		module.exports = function(key, value) {
			return store[key] || (store[key] = value || create(null));
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/require-object-coercible.js
	var require_require_object_coercible = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var isNullOrUndefined = require_is_null_or_undefined();
		var $TypeError = TypeError;
		module.exports = function(it) {
			if (isNullOrUndefined(it)) throw new $TypeError("Can't call method on " + it);
			return it;
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/to-object.js
	var require_to_object = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var requireObjectCoercible = require_require_object_coercible();
		var $Object = Object;
		module.exports = function(argument) {
			return $Object(requireObjectCoercible(argument));
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/has-own-property.js
	var require_has_own_property = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var uncurryThis = require_function_uncurry_this();
		var toObject = require_to_object();
		var hasOwnProperty = uncurryThis({}.hasOwnProperty);
		module.exports = Object.hasOwn || function hasOwn(it, key) {
			return hasOwnProperty(toObject(it), key);
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/uid.js
	var require_uid = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var uncurryThis = require_function_uncurry_this();
		var id = 0;
		var postfix = Math.random();
		var toString = uncurryThis(1.1.toString);
		module.exports = function(key) {
			return "Symbol(" + (key === void 0 ? "" : key) + ")_" + toString(++id + postfix, 36);
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/well-known-symbol.js
	var require_well_known_symbol = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var globalThis = require_global_this();
		var shared = require_shared();
		var hasOwn = require_has_own_property();
		var uid = require_uid();
		var NATIVE_SYMBOL = require_symbol_constructor_detection();
		var USE_SYMBOL_AS_UID = require_use_symbol_as_uid();
		var Symbol = globalThis.Symbol;
		var WellKnownSymbolsStore = shared("wks");
		var createWellKnownSymbol = USE_SYMBOL_AS_UID ? Symbol["for"] || Symbol : Symbol && Symbol.withoutSetter || uid;
		module.exports = function(name) {
			if (!hasOwn(WellKnownSymbolsStore, name)) WellKnownSymbolsStore[name] = NATIVE_SYMBOL && hasOwn(Symbol, name) ? Symbol[name] : createWellKnownSymbol("Symbol." + name);
			return WellKnownSymbolsStore[name];
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/to-primitive.js
	var require_to_primitive = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var call = require_function_call();
		var isObject = require_is_object();
		var isSymbol = require_is_symbol();
		var getMethod = require_get_method();
		var ordinaryToPrimitive = require_ordinary_to_primitive();
		var wellKnownSymbol = require_well_known_symbol();
		var $TypeError = TypeError;
		var TO_PRIMITIVE = wellKnownSymbol("toPrimitive");
		module.exports = function(input, pref) {
			if (!isObject(input) || isSymbol(input)) return input;
			var exoticToPrim = getMethod(input, TO_PRIMITIVE);
			var result;
			if (exoticToPrim) {
				if (pref === void 0) pref = "default";
				result = call(exoticToPrim, input, pref);
				if (!isObject(result) || isSymbol(result)) return result;
				throw new $TypeError("Can't convert object to primitive value");
			}
			if (pref === void 0) pref = "number";
			return ordinaryToPrimitive(input, pref);
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/to-property-key.js
	var require_to_property_key = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var toPrimitive = require_to_primitive();
		var isSymbol = require_is_symbol();
		module.exports = function(argument) {
			var key = toPrimitive(argument, "string");
			return isSymbol(key) ? key : key + "";
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/object-define-property.js
	var require_object_define_property = /* @__PURE__ */ __commonJSMin(((exports) => {
		var DESCRIPTORS = require_descriptors();
		var IE8_DOM_DEFINE = require_ie8_dom_define();
		var V8_PROTOTYPE_DEFINE_BUG = require_v8_prototype_define_bug();
		var anObject = require_an_object();
		var toPropertyKey = require_to_property_key();
		var $TypeError = TypeError;
		var $defineProperty = Object.defineProperty;
		var $getOwnPropertyDescriptor = Object.getOwnPropertyDescriptor;
		var ENUMERABLE = "enumerable";
		var CONFIGURABLE = "configurable";
		var WRITABLE = "writable";
		exports.f = DESCRIPTORS ? V8_PROTOTYPE_DEFINE_BUG ? function defineProperty(O, P, Attributes) {
			anObject(O);
			P = toPropertyKey(P);
			anObject(Attributes);
			if (typeof O === "function" && P === "prototype" && "value" in Attributes && WRITABLE in Attributes && !Attributes[WRITABLE]) {
				var current = $getOwnPropertyDescriptor(O, P);
				if (current && current[WRITABLE]) {
					O[P] = Attributes.value;
					Attributes = {
						configurable: CONFIGURABLE in Attributes ? Attributes[CONFIGURABLE] : current[CONFIGURABLE],
						enumerable: ENUMERABLE in Attributes ? Attributes[ENUMERABLE] : current[ENUMERABLE],
						writable: false
					};
				}
			}
			return $defineProperty(O, P, Attributes);
		} : $defineProperty : function defineProperty(O, P, Attributes) {
			anObject(O);
			P = toPropertyKey(P);
			anObject(Attributes);
			if (IE8_DOM_DEFINE) try {
				return $defineProperty(O, P, Attributes);
			} catch (error) {}
			if ("get" in Attributes || "set" in Attributes) throw new $TypeError("Accessors not supported");
			if ("value" in Attributes) O[P] = Attributes.value;
			return O;
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/function-name.js
	var require_function_name = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var DESCRIPTORS = require_descriptors();
		var hasOwn = require_has_own_property();
		var FunctionPrototype = Function.prototype;
		var getDescriptor = DESCRIPTORS && Object.getOwnPropertyDescriptor;
		var EXISTS = hasOwn(FunctionPrototype, "name");
		var PROPER = EXISTS && function something() {}.name === "something";
		var CONFIGURABLE = EXISTS && (!DESCRIPTORS || DESCRIPTORS && getDescriptor(FunctionPrototype, "name").configurable);
		module.exports = {
			EXISTS,
			PROPER,
			CONFIGURABLE
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/inspect-source.js
	var require_inspect_source = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var uncurryThis = require_function_uncurry_this();
		var isCallable = require_is_callable();
		var store = require_shared_store();
		var functionToString = uncurryThis(Function.toString);
		if (!isCallable(store.inspectSource)) store.inspectSource = function(it) {
			return functionToString(it);
		};
		module.exports = store.inspectSource;
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/weak-map-basic-detection.js
	var require_weak_map_basic_detection = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var globalThis = require_global_this();
		var isCallable = require_is_callable();
		var WeakMap = globalThis.WeakMap;
		module.exports = isCallable(WeakMap) && /native code/.test(String(WeakMap));
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/create-property-descriptor.js
	var require_create_property_descriptor = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		module.exports = function(bitmap, value) {
			return {
				enumerable: !(bitmap & 1),
				configurable: !(bitmap & 2),
				writable: !(bitmap & 4),
				value
			};
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/create-non-enumerable-property.js
	var require_create_non_enumerable_property = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var DESCRIPTORS = require_descriptors();
		var definePropertyModule = require_object_define_property();
		var createPropertyDescriptor = require_create_property_descriptor();
		module.exports = DESCRIPTORS ? function(object, key, value) {
			return definePropertyModule.f(object, key, createPropertyDescriptor(1, value));
		} : function(object, key, value) {
			object[key] = value;
			return object;
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/shared-key.js
	var require_shared_key = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var shared = require_shared();
		var uid = require_uid();
		var keys = shared("keys");
		module.exports = function(key) {
			return keys[key] || (keys[key] = uid(key));
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/hidden-keys.js
	var require_hidden_keys = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		module.exports = {};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/internal-state.js
	var require_internal_state = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var NATIVE_WEAK_MAP = require_weak_map_basic_detection();
		var globalThis = require_global_this();
		var isObject = require_is_object();
		var createNonEnumerableProperty = require_create_non_enumerable_property();
		var hasOwn = require_has_own_property();
		var shared = require_shared_store();
		var sharedKey = require_shared_key();
		var hiddenKeys = require_hidden_keys();
		var OBJECT_ALREADY_INITIALIZED = "Object already initialized";
		var TypeError = globalThis.TypeError;
		var WeakMap = globalThis.WeakMap;
		var set;
		var get;
		var has;
		var enforce = function(it) {
			return has(it) ? get(it) : set(it, {});
		};
		var getterFor = function(TYPE) {
			return function(it) {
				var state;
				if (!isObject(it) || (state = get(it)).type !== TYPE) throw new TypeError("Incompatible receiver, " + TYPE + " required");
				return state;
			};
		};
		if (NATIVE_WEAK_MAP || shared.state) {
			var store = shared.state || (shared.state = new WeakMap());
			store.get = store.get;
			store.has = store.has;
			store.set = store.set;
			set = function(it, metadata) {
				if (store.has(it)) throw new TypeError(OBJECT_ALREADY_INITIALIZED);
				metadata.facade = it;
				store.set(it, metadata);
				return metadata;
			};
			get = function(it) {
				return store.get(it) || {};
			};
			has = function(it) {
				return store.has(it);
			};
		} else {
			var STATE = sharedKey("state");
			hiddenKeys[STATE] = true;
			set = function(it, metadata) {
				if (hasOwn(it, STATE)) throw new TypeError(OBJECT_ALREADY_INITIALIZED);
				metadata.facade = it;
				createNonEnumerableProperty(it, STATE, metadata);
				return metadata;
			};
			get = function(it) {
				return hasOwn(it, STATE) ? it[STATE] : {};
			};
			has = function(it) {
				return hasOwn(it, STATE);
			};
		}
		module.exports = {
			set,
			get,
			has,
			enforce,
			getterFor
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/make-built-in.js
	var require_make_built_in = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var uncurryThis = require_function_uncurry_this();
		var fails = require_fails();
		var isCallable = require_is_callable();
		var hasOwn = require_has_own_property();
		var DESCRIPTORS = require_descriptors();
		var CONFIGURABLE_FUNCTION_NAME = require_function_name().CONFIGURABLE;
		var inspectSource = require_inspect_source();
		var InternalStateModule = require_internal_state();
		var enforceInternalState = InternalStateModule.enforce;
		var getInternalState = InternalStateModule.get;
		var $String = String;
		var defineProperty = Object.defineProperty;
		var stringSlice = uncurryThis("".slice);
		var replace = uncurryThis("".replace);
		var join = uncurryThis([].join);
		var CONFIGURABLE_LENGTH = DESCRIPTORS && !fails(function() {
			return defineProperty(function() {}, "length", { value: 8 }).length !== 8;
		});
		var TEMPLATE = String(String).split("String");
		var makeBuiltIn = module.exports = function(value, name, options) {
			if (stringSlice($String(name), 0, 7) === "Symbol(") name = "[" + replace($String(name), /^Symbol\(([^)]*)\).*$/, "$1") + "]";
			if (options && options.getter) name = "get " + name;
			if (options && options.setter) name = "set " + name;
			if (!hasOwn(value, "name") || CONFIGURABLE_FUNCTION_NAME && value.name !== name) {
				if (DESCRIPTORS) defineProperty(value, "name", {
					value: name,
					configurable: true
				});
				else value.name = name;
			}
			if (CONFIGURABLE_LENGTH && options && hasOwn(options, "arity") && value.length !== options.arity) defineProperty(value, "length", { value: options.arity });
			try {
				if (options && hasOwn(options, "constructor") && options.constructor) {
					if (DESCRIPTORS) defineProperty(value, "prototype", { writable: false });
				} else if (value.prototype) value.prototype = void 0;
			} catch (error) {}
			var state = enforceInternalState(value);
			if (!hasOwn(state, "source")) state.source = join(TEMPLATE, typeof name == "string" ? name : "");
			return value;
		};
		Function.prototype.toString = makeBuiltIn(function toString() {
			return isCallable(this) && getInternalState(this).source || inspectSource(this);
		}, "toString");
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/define-built-in.js
	var require_define_built_in = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var isCallable = require_is_callable();
		var definePropertyModule = require_object_define_property();
		var makeBuiltIn = require_make_built_in();
		var defineGlobalProperty = require_define_global_property();
		module.exports = function(O, key, value, options) {
			if (!options) options = {};
			var simple = options.enumerable;
			var name = options.name !== void 0 ? options.name : key;
			if (isCallable(value)) makeBuiltIn(value, name, options);
			if (options.global) {
				if (simple) O[key] = value;
				else defineGlobalProperty(key, value);
			} else {
				try {
					if (!options.unsafe) delete O[key];
					else if (O[key]) simple = true;
				} catch (error) {}
				if (simple) O[key] = value;
				else definePropertyModule.f(O, key, {
					value,
					enumerable: false,
					configurable: !options.nonConfigurable,
					writable: !options.nonWritable
				});
			}
			return O;
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/to-string-tag-support.js
	var require_to_string_tag_support = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var TO_STRING_TAG = require_well_known_symbol()("toStringTag");
		var test = {};
		test[TO_STRING_TAG] = "z";
		module.exports = String(test) === "[object z]";
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/classof-raw.js
	var require_classof_raw = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var uncurryThis = require_function_uncurry_this();
		var toString = uncurryThis({}.toString);
		var stringSlice = uncurryThis("".slice);
		module.exports = function(it) {
			return stringSlice(toString(it), 8, -1);
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/classof.js
	var require_classof = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var TO_STRING_TAG_SUPPORT = require_to_string_tag_support();
		var isCallable = require_is_callable();
		var classofRaw = require_classof_raw();
		var TO_STRING_TAG = require_well_known_symbol()("toStringTag");
		var $Object = Object;
		var CORRECT_ARGUMENTS = classofRaw(function() {
			return arguments;
		}()) === "Arguments";
		var tryGet = function(it, key) {
			try {
				return it[key];
			} catch (error) {}
		};
		module.exports = TO_STRING_TAG_SUPPORT ? classofRaw : function(it) {
			var O, tag, result;
			return it === void 0 ? "Undefined" : it === null ? "Null" : typeof (tag = tryGet(O = $Object(it), TO_STRING_TAG)) == "string" ? tag : CORRECT_ARGUMENTS ? classofRaw(O) : (result = classofRaw(O)) === "Object" && isCallable(O.callee) ? "Arguments" : result;
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/to-string.js
	var require_to_string = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var classof = require_classof();
		var $String = String;
		module.exports = function(argument) {
			if (classof(argument) === "Symbol") throw new TypeError("Cannot convert a Symbol value to a string");
			return $String(argument);
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/normalize-string-argument.js
	var require_normalize_string_argument = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var toString = require_to_string();
		module.exports = function(argument, $default) {
			return argument === void 0 ? arguments.length < 2 ? "" : $default : toString(argument);
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/error-to-string.js
	var require_error_to_string = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var DESCRIPTORS = require_descriptors();
		var fails = require_fails();
		var anObject = require_an_object();
		var normalizeStringArgument = require_normalize_string_argument();
		var nativeErrorToString = Error.prototype.toString;
		var INCORRECT_TO_STRING = fails(function() {
			if (DESCRIPTORS) {
				var object = Object.create(Object.defineProperty({}, "name", { get: function() {
					return this === object;
				} }));
				if (nativeErrorToString.call(object) !== "true") return true;
			}
			return nativeErrorToString.call({
				message: 1,
				name: 2
			}) !== "2: 1" || nativeErrorToString.call({}) !== "Error";
		});
		module.exports = INCORRECT_TO_STRING ? function toString() {
			var O = anObject(this);
			var name = normalizeStringArgument(O.name, "Error");
			var message = normalizeStringArgument(O.message);
			return !name ? message : !message ? name : name + ": " + message;
		} : nativeErrorToString;
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/modules/es.error.to-string.js
	var require_es_error_to_string = /* @__PURE__ */ __commonJSMin((() => {
		var defineBuiltIn = require_define_built_in();
		var errorToString = require_error_to_string();
		var ErrorPrototype = Error.prototype;
		if (ErrorPrototype.toString !== errorToString) defineBuiltIn(ErrorPrototype, "toString", errorToString);
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/object-to-string.js
	var require_object_to_string = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var TO_STRING_TAG_SUPPORT = require_to_string_tag_support();
		var classof = require_classof();
		module.exports = TO_STRING_TAG_SUPPORT ? {}.toString : function toString() {
			return "[object " + classof(this) + "]";
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/modules/es.object.to-string.js
	var require_es_object_to_string = /* @__PURE__ */ __commonJSMin((() => {
		var TO_STRING_TAG_SUPPORT = require_to_string_tag_support();
		var defineBuiltIn = require_define_built_in();
		var toString = require_object_to_string();
		if (!TO_STRING_TAG_SUPPORT) defineBuiltIn(Object.prototype, "toString", toString, { unsafe: true });
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/object-property-is-enumerable.js
	var require_object_property_is_enumerable = /* @__PURE__ */ __commonJSMin(((exports) => {
		var $propertyIsEnumerable = {}.propertyIsEnumerable;
		var getOwnPropertyDescriptor = Object.getOwnPropertyDescriptor;
		var NASHORN_BUG = getOwnPropertyDescriptor && !$propertyIsEnumerable.call({ 1: 2 }, 1);
		exports.f = NASHORN_BUG ? function propertyIsEnumerable(V) {
			var descriptor = getOwnPropertyDescriptor(this, V);
			return !!descriptor && descriptor.enumerable;
		} : $propertyIsEnumerable;
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/indexed-object.js
	var require_indexed_object = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var uncurryThis = require_function_uncurry_this();
		var fails = require_fails();
		var classof = require_classof_raw();
		var $Object = Object;
		var split = uncurryThis("".split);
		module.exports = fails(function() {
			return !$Object("z").propertyIsEnumerable(0);
		}) ? function(it) {
			return classof(it) === "String" ? split(it, "") : $Object(it);
		} : $Object;
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/to-indexed-object.js
	var require_to_indexed_object = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var IndexedObject = require_indexed_object();
		var requireObjectCoercible = require_require_object_coercible();
		module.exports = function(it) {
			return IndexedObject(requireObjectCoercible(it));
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/object-get-own-property-descriptor.js
	var require_object_get_own_property_descriptor = /* @__PURE__ */ __commonJSMin(((exports) => {
		var DESCRIPTORS = require_descriptors();
		var call = require_function_call();
		var propertyIsEnumerableModule = require_object_property_is_enumerable();
		var createPropertyDescriptor = require_create_property_descriptor();
		var toIndexedObject = require_to_indexed_object();
		var toPropertyKey = require_to_property_key();
		var hasOwn = require_has_own_property();
		var IE8_DOM_DEFINE = require_ie8_dom_define();
		var $getOwnPropertyDescriptor = Object.getOwnPropertyDescriptor;
		exports.f = DESCRIPTORS ? $getOwnPropertyDescriptor : function getOwnPropertyDescriptor(O, P) {
			O = toIndexedObject(O);
			P = toPropertyKey(P);
			if (IE8_DOM_DEFINE) try {
				return $getOwnPropertyDescriptor(O, P);
			} catch (error) {}
			if (hasOwn(O, P)) return createPropertyDescriptor(!call(propertyIsEnumerableModule.f, O, P), O[P]);
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/math-trunc.js
	var require_math_trunc = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var ceil = Math.ceil;
		var floor = Math.floor;
		module.exports = Math.trunc || function trunc(x) {
			var n = +x;
			return (n > 0 ? floor : ceil)(n);
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/to-integer-or-infinity.js
	var require_to_integer_or_infinity = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var trunc = require_math_trunc();
		module.exports = function(argument) {
			var number = +argument;
			return number !== number || number === 0 ? 0 : trunc(number);
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/to-absolute-index.js
	var require_to_absolute_index = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var toIntegerOrInfinity = require_to_integer_or_infinity();
		var max = Math.max;
		var min = Math.min;
		module.exports = function(index, length) {
			var integer = toIntegerOrInfinity(index);
			return integer < 0 ? max(integer + length, 0) : min(integer, length);
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/to-length.js
	var require_to_length = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var toIntegerOrInfinity = require_to_integer_or_infinity();
		var min = Math.min;
		module.exports = function(argument) {
			var len = toIntegerOrInfinity(argument);
			return len > 0 ? min(len, 9007199254740991) : 0;
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/length-of-array-like.js
	var require_length_of_array_like = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var toLength = require_to_length();
		module.exports = function(obj) {
			return toLength(obj.length);
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/array-includes.js
	var require_array_includes = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var toIndexedObject = require_to_indexed_object();
		var toAbsoluteIndex = require_to_absolute_index();
		var lengthOfArrayLike = require_length_of_array_like();
		var createMethod = function(IS_INCLUDES) {
			return function($this, el, fromIndex) {
				var O = toIndexedObject($this);
				var length = lengthOfArrayLike(O);
				if (length === 0) return !IS_INCLUDES && -1;
				var index = toAbsoluteIndex(fromIndex, length);
				var value;
				if (IS_INCLUDES && el !== el) while (length > index) {
					value = O[index++];
					if (value !== value) return true;
				}
				else for (; length > index; index++) if ((IS_INCLUDES || index in O) && O[index] === el) return IS_INCLUDES || index || 0;
				return !IS_INCLUDES && -1;
			};
		};
		module.exports = {
			includes: createMethod(true),
			indexOf: createMethod(false)
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/object-keys-internal.js
	var require_object_keys_internal = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var uncurryThis = require_function_uncurry_this();
		var hasOwn = require_has_own_property();
		var toIndexedObject = require_to_indexed_object();
		var indexOf = require_array_includes().indexOf;
		var hiddenKeys = require_hidden_keys();
		var push = uncurryThis([].push);
		module.exports = function(object, names) {
			var O = toIndexedObject(object);
			var i = 0;
			var result = [];
			var key;
			for (key in O) !hasOwn(hiddenKeys, key) && hasOwn(O, key) && push(result, key);
			while (names.length > i) if (hasOwn(O, key = names[i++])) ~indexOf(result, key) || push(result, key);
			return result;
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/enum-bug-keys.js
	var require_enum_bug_keys = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		module.exports = [
			"constructor",
			"hasOwnProperty",
			"isPrototypeOf",
			"propertyIsEnumerable",
			"toLocaleString",
			"toString",
			"valueOf"
		];
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/object-get-own-property-names.js
	var require_object_get_own_property_names = /* @__PURE__ */ __commonJSMin(((exports) => {
		var internalObjectKeys = require_object_keys_internal();
		var hiddenKeys = require_enum_bug_keys().concat("length", "prototype");
		exports.f = Object.getOwnPropertyNames || function getOwnPropertyNames(O) {
			return internalObjectKeys(O, hiddenKeys);
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/object-get-own-property-symbols.js
	var require_object_get_own_property_symbols = /* @__PURE__ */ __commonJSMin(((exports) => {
		exports.f = Object.getOwnPropertySymbols;
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/own-keys.js
	var require_own_keys = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var getBuiltIn = require_get_built_in();
		var uncurryThis = require_function_uncurry_this();
		var getOwnPropertyNamesModule = require_object_get_own_property_names();
		var getOwnPropertySymbolsModule = require_object_get_own_property_symbols();
		var anObject = require_an_object();
		var concat = uncurryThis([].concat);
		module.exports = getBuiltIn("Reflect", "ownKeys") || function ownKeys(it) {
			var keys = getOwnPropertyNamesModule.f(anObject(it));
			var getOwnPropertySymbols = getOwnPropertySymbolsModule.f;
			return getOwnPropertySymbols ? concat(keys, getOwnPropertySymbols(it)) : keys;
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/copy-constructor-properties.js
	var require_copy_constructor_properties = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var hasOwn = require_has_own_property();
		var ownKeys = require_own_keys();
		var getOwnPropertyDescriptorModule = require_object_get_own_property_descriptor();
		var definePropertyModule = require_object_define_property();
		module.exports = function(target, source, exceptions) {
			var keys = ownKeys(source);
			var defineProperty = definePropertyModule.f;
			var getOwnPropertyDescriptor = getOwnPropertyDescriptorModule.f;
			for (var i = 0; i < keys.length; i++) {
				var key = keys[i];
				if (!hasOwn(target, key) && !(exceptions && hasOwn(exceptions, key))) defineProperty(target, key, getOwnPropertyDescriptor(source, key));
			}
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/is-forced.js
	var require_is_forced = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var fails = require_fails();
		var isCallable = require_is_callable();
		var replacement = /#|\.prototype\./;
		var isForced = function(feature, detection) {
			var value = data[normalize(feature)];
			return value === POLYFILL ? true : value === NATIVE ? false : isCallable(detection) ? fails(detection) : !!detection;
		};
		var normalize = isForced.normalize = function(string) {
			return String(string).replace(replacement, ".").toLowerCase();
		};
		var data = isForced.data = {};
		var NATIVE = isForced.NATIVE = "N";
		var POLYFILL = isForced.POLYFILL = "P";
		module.exports = isForced;
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/export.js
	var require_export = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var globalThis = require_global_this();
		var getOwnPropertyDescriptor = require_object_get_own_property_descriptor().f;
		var createNonEnumerableProperty = require_create_non_enumerable_property();
		var defineBuiltIn = require_define_built_in();
		var defineGlobalProperty = require_define_global_property();
		var copyConstructorProperties = require_copy_constructor_properties();
		var isForced = require_is_forced();
		module.exports = function(options, source) {
			var TARGET = options.target;
			var GLOBAL = options.global;
			var STATIC = options.stat;
			var FORCED, target, key, targetProperty, sourceProperty, descriptor;
			if (GLOBAL) target = globalThis;
			else if (STATIC) target = globalThis[TARGET] || defineGlobalProperty(TARGET, {});
			else target = globalThis[TARGET] && globalThis[TARGET].prototype;
			if (target) for (key in source) {
				sourceProperty = source[key];
				if (options.dontCallGetSet) {
					descriptor = getOwnPropertyDescriptor(target, key);
					targetProperty = descriptor && descriptor.value;
				} else targetProperty = target[key];
				FORCED = isForced(GLOBAL ? key : TARGET + (STATIC ? "." : "#") + key, options.forced);
				if (!FORCED && targetProperty !== void 0) {
					if (typeof sourceProperty == typeof targetProperty) continue;
					copyConstructorProperties(sourceProperty, targetProperty);
				}
				if (options.sham || targetProperty && targetProperty.sham) createNonEnumerableProperty(sourceProperty, "sham", true);
				defineBuiltIn(target, key, sourceProperty, options);
			}
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/validate-arguments-length.js
	var require_validate_arguments_length = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var $TypeError = TypeError;
		module.exports = function(passed, required) {
			if (passed < required) throw new $TypeError("Not enough arguments");
			return passed;
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/base64-map.js
	var require_base64_map = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var commonAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789";
		var base64Alphabet = commonAlphabet + "+/";
		var base64UrlAlphabet = commonAlphabet + "-_";
		var inverse = function(characters) {
			var result = {};
			var index = 0;
			for (; index < 64; index++) result[characters.charAt(index)] = index;
			return result;
		};
		module.exports = {
			i2c: base64Alphabet,
			c2i: inverse(base64Alphabet),
			i2cUrl: base64UrlAlphabet,
			c2iUrl: inverse(base64UrlAlphabet)
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/modules/web.atob.js
	var require_web_atob = /* @__PURE__ */ __commonJSMin((() => {
		var $ = require_export();
		var globalThis = require_global_this();
		var getBuiltIn = require_get_built_in();
		var uncurryThis = require_function_uncurry_this();
		var call = require_function_call();
		var fails = require_fails();
		var toString = require_to_string();
		var validateArgumentsLength = require_validate_arguments_length();
		var c2i = require_base64_map().c2i;
		var disallowed = /[^\d+/a-z]/i;
		var whitespaces = /[\t\n\f\r ]+/g;
		var finalEq = /[=]{1,2}$/;
		var $atob = getBuiltIn("atob");
		var $Array = Array;
		var fromCharCode = String.fromCharCode;
		var charAt = uncurryThis("".charAt);
		var replace = uncurryThis("".replace);
		var join = uncurryThis([].join);
		var exec = uncurryThis(disallowed.exec);
		var BASIC = !!$atob && !fails(function() {
			return $atob("aGk=") !== "hi";
		});
		var NO_SPACES_IGNORE = BASIC && fails(function() {
			return $atob(" ") !== "";
		});
		var NO_ENCODING_CHECK = BASIC && !fails(function() {
			$atob("a");
		});
		var NO_ARG_RECEIVING_CHECK = BASIC && !fails(function() {
			$atob();
		});
		var WRONG_ARITY = BASIC && $atob.length !== 1;
		$({
			global: true,
			bind: true,
			enumerable: true,
			forced: !BASIC || NO_SPACES_IGNORE || NO_ENCODING_CHECK || NO_ARG_RECEIVING_CHECK || WRONG_ARITY
		}, { atob: function atob(data) {
			validateArgumentsLength(arguments.length, 1);
			if (BASIC && !NO_SPACES_IGNORE && !NO_ENCODING_CHECK) return call($atob, globalThis, data);
			var string = replace(toString(data), whitespaces, "");
			var position = 0;
			var bc = 0;
			var length, chr, bs;
			if (!(string.length & 3)) string = replace(string, finalEq, "");
			length = string.length;
			var lenmod = length & 3;
			if (lenmod === 1 || exec(disallowed, string)) throw new (getBuiltIn("DOMException"))("The string is not correctly encoded", "InvalidCharacterError");
			var output = new $Array((length >> 2) * 3 + (lenmod ? lenmod - 1 : 0));
			var outputIndex = 0;
			while (position < length) {
				chr = charAt(string, position++);
				bs = bc & 3 ? (bs << 6) + c2i[chr] : c2i[chr];
				if (bc++ & 3) output[outputIndex++] = fromCharCode(255 & bs >> (-2 * bc & 6));
			}
			return join(output, "");
		} });
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/environment.js
	var require_environment = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var globalThis = require_global_this();
		var userAgent = require_environment_user_agent();
		var classof = require_classof_raw();
		var userAgentStartsWith = function(string) {
			return userAgent.slice(0, string.length) === string;
		};
		module.exports = (function() {
			if (userAgentStartsWith("Bun/")) return "BUN";
			if (userAgentStartsWith("Cloudflare-Workers")) return "CLOUDFLARE";
			if (userAgentStartsWith("Deno/")) return "DENO";
			if (userAgentStartsWith("Node.js/")) return "NODE";
			if (globalThis.Bun && typeof Bun.version == "string") return "BUN";
			if (globalThis.Deno && typeof Deno.version == "object") return "DENO";
			if (classof(globalThis.process) === "process") return "NODE";
			if (globalThis.window && globalThis.document) return "BROWSER";
			return "REST";
		})();
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/environment-is-node.js
	var require_environment_is_node = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var ENVIRONMENT = require_environment();
		module.exports = ENVIRONMENT === "NODE";
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/get-built-in-node-module.js
	var require_get_built_in_node_module = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var globalThis = require_global_this();
		var IS_NODE = require_environment_is_node();
		module.exports = function(name) {
			if (IS_NODE) {
				try {
					return globalThis.process.getBuiltinModule(name);
				} catch (error) {}
				try {
					return Function("return require(\"" + name + "\")")();
				} catch (error) {}
			}
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/object-keys.js
	var require_object_keys = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var internalObjectKeys = require_object_keys_internal();
		var enumBugKeys = require_enum_bug_keys();
		module.exports = Object.keys || function keys(O) {
			return internalObjectKeys(O, enumBugKeys);
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/object-define-properties.js
	var require_object_define_properties = /* @__PURE__ */ __commonJSMin(((exports) => {
		var DESCRIPTORS = require_descriptors();
		var V8_PROTOTYPE_DEFINE_BUG = require_v8_prototype_define_bug();
		var definePropertyModule = require_object_define_property();
		var anObject = require_an_object();
		var toIndexedObject = require_to_indexed_object();
		var objectKeys = require_object_keys();
		exports.f = DESCRIPTORS && !V8_PROTOTYPE_DEFINE_BUG ? Object.defineProperties : function defineProperties(O, Properties) {
			anObject(O);
			var props = toIndexedObject(Properties);
			var keys = objectKeys(Properties);
			var length = keys.length;
			var index = 0;
			var key;
			while (length > index) definePropertyModule.f(O, key = keys[index++], props[key]);
			return O;
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/html.js
	var require_html = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var getBuiltIn = require_get_built_in();
		module.exports = getBuiltIn("document", "documentElement");
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/object-create.js
	var require_object_create = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var anObject = require_an_object();
		var definePropertiesModule = require_object_define_properties();
		var enumBugKeys = require_enum_bug_keys();
		var hiddenKeys = require_hidden_keys();
		var html = require_html();
		var documentCreateElement = require_document_create_element();
		var sharedKey = require_shared_key();
		var GT = ">";
		var LT = "<";
		var PROTOTYPE = "prototype";
		var SCRIPT = "script";
		var IE_PROTO = sharedKey("IE_PROTO");
		var EmptyConstructor = function() {};
		var scriptTag = function(content) {
			return LT + SCRIPT + GT + content + LT + "/" + SCRIPT + GT;
		};
		var NullProtoObjectViaActiveX = function(activeXDocument) {
			activeXDocument.write(scriptTag(""));
			activeXDocument.close();
			var temp = activeXDocument.parentWindow.Object;
			activeXDocument = null;
			return temp;
		};
		var NullProtoObjectViaIFrame = function() {
			var iframe = documentCreateElement("iframe");
			var JS = "java" + SCRIPT + ":";
			var iframeDocument;
			iframe.style.display = "none";
			html.appendChild(iframe);
			iframe.src = String(JS);
			iframeDocument = iframe.contentWindow.document;
			iframeDocument.open();
			iframeDocument.write(scriptTag("document.F=Object"));
			iframeDocument.close();
			return iframeDocument.F;
		};
		var activeXDocument;
		var NullProtoObject = function() {
			try {
				activeXDocument = new ActiveXObject("htmlfile");
			} catch (error) {}
			NullProtoObject = typeof document != "undefined" ? document.domain && activeXDocument ? NullProtoObjectViaActiveX(activeXDocument) : NullProtoObjectViaIFrame() : NullProtoObjectViaActiveX(activeXDocument);
			var length = enumBugKeys.length;
			while (length--) delete NullProtoObject[PROTOTYPE][enumBugKeys[length]];
			return NullProtoObject();
		};
		hiddenKeys[IE_PROTO] = true;
		module.exports = Object.create || function create(O, Properties) {
			var result;
			if (O !== null) {
				EmptyConstructor[PROTOTYPE] = anObject(O);
				result = new EmptyConstructor();
				EmptyConstructor[PROTOTYPE] = null;
				result[IE_PROTO] = O;
			} else result = NullProtoObject();
			return Properties === void 0 ? result : definePropertiesModule.f(result, Properties);
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/define-built-in-accessor.js
	var require_define_built_in_accessor = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var makeBuiltIn = require_make_built_in();
		var defineProperty = require_object_define_property();
		module.exports = function(target, name, descriptor) {
			if (descriptor.get) makeBuiltIn(descriptor.get, name, { getter: true });
			if (descriptor.set) makeBuiltIn(descriptor.set, name, { setter: true });
			return defineProperty.f(target, name, descriptor);
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/an-instance.js
	var require_an_instance = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var isPrototypeOf = require_object_is_prototype_of();
		var $TypeError = TypeError;
		module.exports = function(it, Prototype) {
			if (isPrototypeOf(Prototype, it)) return it;
			throw new $TypeError("Incorrect invocation");
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/dom-exception-constants.js
	var require_dom_exception_constants = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		module.exports = {
			IndexSizeError: {
				s: "INDEX_SIZE_ERR",
				c: 1,
				m: 1
			},
			DOMStringSizeError: {
				s: "DOMSTRING_SIZE_ERR",
				c: 2,
				m: 0
			},
			HierarchyRequestError: {
				s: "HIERARCHY_REQUEST_ERR",
				c: 3,
				m: 1
			},
			WrongDocumentError: {
				s: "WRONG_DOCUMENT_ERR",
				c: 4,
				m: 1
			},
			InvalidCharacterError: {
				s: "INVALID_CHARACTER_ERR",
				c: 5,
				m: 1
			},
			NoDataAllowedError: {
				s: "NO_DATA_ALLOWED_ERR",
				c: 6,
				m: 0
			},
			NoModificationAllowedError: {
				s: "NO_MODIFICATION_ALLOWED_ERR",
				c: 7,
				m: 1
			},
			NotFoundError: {
				s: "NOT_FOUND_ERR",
				c: 8,
				m: 1
			},
			NotSupportedError: {
				s: "NOT_SUPPORTED_ERR",
				c: 9,
				m: 1
			},
			InUseAttributeError: {
				s: "INUSE_ATTRIBUTE_ERR",
				c: 10,
				m: 1
			},
			InvalidStateError: {
				s: "INVALID_STATE_ERR",
				c: 11,
				m: 1
			},
			SyntaxError: {
				s: "SYNTAX_ERR",
				c: 12,
				m: 1
			},
			InvalidModificationError: {
				s: "INVALID_MODIFICATION_ERR",
				c: 13,
				m: 1
			},
			NamespaceError: {
				s: "NAMESPACE_ERR",
				c: 14,
				m: 1
			},
			InvalidAccessError: {
				s: "INVALID_ACCESS_ERR",
				c: 15,
				m: 1
			},
			ValidationError: {
				s: "VALIDATION_ERR",
				c: 16,
				m: 0
			},
			TypeMismatchError: {
				s: "TYPE_MISMATCH_ERR",
				c: 17,
				m: 1
			},
			SecurityError: {
				s: "SECURITY_ERR",
				c: 18,
				m: 1
			},
			NetworkError: {
				s: "NETWORK_ERR",
				c: 19,
				m: 1
			},
			AbortError: {
				s: "ABORT_ERR",
				c: 20,
				m: 1
			},
			URLMismatchError: {
				s: "URL_MISMATCH_ERR",
				c: 21,
				m: 1
			},
			QuotaExceededError: {
				s: "QUOTA_EXCEEDED_ERR",
				c: 22,
				m: 1
			},
			TimeoutError: {
				s: "TIMEOUT_ERR",
				c: 23,
				m: 1
			},
			InvalidNodeTypeError: {
				s: "INVALID_NODE_TYPE_ERR",
				c: 24,
				m: 1
			},
			DataCloneError: {
				s: "DATA_CLONE_ERR",
				c: 25,
				m: 1
			}
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/error-stack-clear.js
	var require_error_stack_clear = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var uncurryThis = require_function_uncurry_this();
		var $Error = Error;
		var replace = uncurryThis("".replace);
		var TEST = (function(arg) {
			return String(new $Error(arg).stack);
		})("zxcasd");
		var V8_OR_CHAKRA_STACK_ENTRY = /\n\s*at [^:]*:[^\n]*/;
		var IS_V8_OR_CHAKRA_STACK = V8_OR_CHAKRA_STACK_ENTRY.test(TEST);
		module.exports = function(stack, dropEntries) {
			if (IS_V8_OR_CHAKRA_STACK && typeof stack == "string" && !$Error.prepareStackTrace) while (dropEntries--) stack = replace(stack, V8_OR_CHAKRA_STACK_ENTRY, "");
			return stack;
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/modules/web.dom-exception.constructor.js
	var require_web_dom_exception_constructor = /* @__PURE__ */ __commonJSMin((() => {
		var $ = require_export();
		var getBuiltIn = require_get_built_in();
		var getBuiltInNodeModule = require_get_built_in_node_module();
		var fails = require_fails();
		var create = require_object_create();
		var createPropertyDescriptor = require_create_property_descriptor();
		var defineProperty = require_object_define_property().f;
		var defineBuiltIn = require_define_built_in();
		var defineBuiltInAccessor = require_define_built_in_accessor();
		var hasOwn = require_has_own_property();
		var anInstance = require_an_instance();
		var anObject = require_an_object();
		var errorToString = require_error_to_string();
		var normalizeStringArgument = require_normalize_string_argument();
		var DOMExceptionConstants = require_dom_exception_constants();
		var clearErrorStack = require_error_stack_clear();
		var InternalStateModule = require_internal_state();
		var DESCRIPTORS = require_descriptors();
		var IS_PURE = require_is_pure();
		var DOM_EXCEPTION = "DOMException";
		var DATA_CLONE_ERR = "DATA_CLONE_ERR";
		var Error = getBuiltIn("Error");
		var NativeDOMException = getBuiltIn(DOM_EXCEPTION) || (function() {
			try {
				new ((getBuiltIn("MessageChannel")) || (getBuiltInNodeModule("worker_threads")).MessageChannel)().port1.postMessage(/* @__PURE__ */ new WeakMap());
			} catch (error) {
				if (error.name === DATA_CLONE_ERR && error.code === 25) return error.constructor;
			}
		})();
		var NativeDOMExceptionPrototype = NativeDOMException && NativeDOMException.prototype;
		var ErrorPrototype = Error.prototype;
		var setInternalState = InternalStateModule.set;
		var getInternalState = InternalStateModule.getterFor(DOM_EXCEPTION);
		var HAS_STACK = "stack" in new Error(DOM_EXCEPTION);
		var codeFor = function(name) {
			return hasOwn(DOMExceptionConstants, name) && DOMExceptionConstants[name].m ? DOMExceptionConstants[name].c : 0;
		};
		var $DOMException = function DOMException() {
			anInstance(this, DOMExceptionPrototype);
			var argumentsLength = arguments.length;
			var message = normalizeStringArgument(argumentsLength < 1 ? void 0 : arguments[0]);
			var name = normalizeStringArgument(argumentsLength < 2 ? void 0 : arguments[1], "Error");
			var code = codeFor(name);
			setInternalState(this, {
				type: DOM_EXCEPTION,
				name,
				message,
				code
			});
			if (!DESCRIPTORS) {
				this.name = name;
				this.message = message;
				this.code = code;
			}
			if (HAS_STACK) {
				var error = new Error(message);
				error.name = DOM_EXCEPTION;
				defineProperty(this, "stack", createPropertyDescriptor(1, clearErrorStack(error.stack, 1)));
			}
		};
		var DOMExceptionPrototype = $DOMException.prototype = create(ErrorPrototype);
		var createGetterDescriptor = function(get) {
			return {
				enumerable: true,
				configurable: true,
				get
			};
		};
		var getterFor = function(key) {
			return createGetterDescriptor(function() {
				return getInternalState(this)[key];
			});
		};
		if (DESCRIPTORS) {
			defineBuiltInAccessor(DOMExceptionPrototype, "code", getterFor("code"));
			defineBuiltInAccessor(DOMExceptionPrototype, "message", getterFor("message"));
			defineBuiltInAccessor(DOMExceptionPrototype, "name", getterFor("name"));
		}
		defineProperty(DOMExceptionPrototype, "constructor", createPropertyDescriptor(1, $DOMException));
		var INCORRECT_CONSTRUCTOR = fails(function() {
			return !(new NativeDOMException() instanceof Error);
		});
		var INCORRECT_TO_STRING = INCORRECT_CONSTRUCTOR || fails(function() {
			return ErrorPrototype.toString !== errorToString || String(new NativeDOMException(1, 2)) !== "2: 1";
		});
		var INCORRECT_CODE = INCORRECT_CONSTRUCTOR || fails(function() {
			return new NativeDOMException(1, "DataCloneError").code !== 25;
		});
		var MISSED_CONSTANTS = INCORRECT_CONSTRUCTOR || NativeDOMException[DATA_CLONE_ERR] !== 25 || NativeDOMExceptionPrototype[DATA_CLONE_ERR] !== 25;
		var FORCED_CONSTRUCTOR = IS_PURE ? INCORRECT_TO_STRING || INCORRECT_CODE || MISSED_CONSTANTS : INCORRECT_CONSTRUCTOR;
		$({
			global: true,
			constructor: true,
			forced: FORCED_CONSTRUCTOR
		}, { DOMException: FORCED_CONSTRUCTOR ? $DOMException : NativeDOMException });
		var PolyfilledDOMException = getBuiltIn(DOM_EXCEPTION);
		var PolyfilledDOMExceptionPrototype = PolyfilledDOMException.prototype;
		if (INCORRECT_TO_STRING && (IS_PURE || NativeDOMException === PolyfilledDOMException)) defineBuiltIn(PolyfilledDOMExceptionPrototype, "toString", errorToString);
		if (INCORRECT_CODE && DESCRIPTORS && NativeDOMException === PolyfilledDOMException) defineBuiltInAccessor(PolyfilledDOMExceptionPrototype, "code", createGetterDescriptor(function() {
			return codeFor(anObject(this).name);
		}));
		for (var key in DOMExceptionConstants) if (hasOwn(DOMExceptionConstants, key)) {
			var constant = DOMExceptionConstants[key];
			var constantName = constant.s;
			var descriptor = createPropertyDescriptor(6, constant.c);
			if (!hasOwn(PolyfilledDOMException, constantName)) defineProperty(PolyfilledDOMException, constantName, descriptor);
			if (!hasOwn(PolyfilledDOMExceptionPrototype, constantName)) defineProperty(PolyfilledDOMExceptionPrototype, constantName, descriptor);
		}
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/function-uncurry-this-accessor.js
	var require_function_uncurry_this_accessor = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var uncurryThis = require_function_uncurry_this();
		var aCallable = require_a_callable();
		module.exports = function(object, key, method) {
			try {
				return uncurryThis(aCallable(Object.getOwnPropertyDescriptor(object, key)[method]));
			} catch (error) {}
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/is-possible-prototype.js
	var require_is_possible_prototype = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var isObject = require_is_object();
		module.exports = function(argument) {
			return isObject(argument) || argument === null;
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/a-possible-prototype.js
	var require_a_possible_prototype = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var isPossiblePrototype = require_is_possible_prototype();
		var $String = String;
		var $TypeError = TypeError;
		module.exports = function(argument) {
			if (isPossiblePrototype(argument)) return argument;
			throw new $TypeError("Can't set " + $String(argument) + " as a prototype");
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/object-set-prototype-of.js
	var require_object_set_prototype_of = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var uncurryThisAccessor = require_function_uncurry_this_accessor();
		var isObject = require_is_object();
		var requireObjectCoercible = require_require_object_coercible();
		var aPossiblePrototype = require_a_possible_prototype();
		module.exports = Object.setPrototypeOf || ("__proto__" in {} ? function() {
			var CORRECT_SETTER = false;
			var test = {};
			var setter;
			try {
				setter = uncurryThisAccessor(Object.prototype, "__proto__", "set");
				setter(test, []);
				CORRECT_SETTER = test instanceof Array;
			} catch (error) {}
			return function setPrototypeOf(O, proto) {
				requireObjectCoercible(O);
				aPossiblePrototype(proto);
				if (!isObject(O)) return O;
				if (CORRECT_SETTER) setter(O, proto);
				else O.__proto__ = proto;
				return O;
			};
		}() : void 0);
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/inherit-if-required.js
	var require_inherit_if_required = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var isCallable = require_is_callable();
		var isObject = require_is_object();
		var setPrototypeOf = require_object_set_prototype_of();
		module.exports = function($this, dummy, Wrapper) {
			var NewTarget, NewTargetPrototype;
			if (setPrototypeOf && isCallable(NewTarget = dummy.constructor) && NewTarget !== Wrapper && isObject(NewTargetPrototype = NewTarget.prototype) && NewTargetPrototype !== Wrapper.prototype) setPrototypeOf($this, NewTargetPrototype);
			return $this;
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/modules/web.dom-exception.stack.js
	var require_web_dom_exception_stack = /* @__PURE__ */ __commonJSMin((() => {
		var $ = require_export();
		var globalThis = require_global_this();
		var getBuiltIn = require_get_built_in();
		var createPropertyDescriptor = require_create_property_descriptor();
		var defineProperty = require_object_define_property().f;
		var hasOwn = require_has_own_property();
		var anInstance = require_an_instance();
		var inheritIfRequired = require_inherit_if_required();
		var normalizeStringArgument = require_normalize_string_argument();
		var DOMExceptionConstants = require_dom_exception_constants();
		var clearErrorStack = require_error_stack_clear();
		var DESCRIPTORS = require_descriptors();
		var IS_PURE = require_is_pure();
		var DOM_EXCEPTION = "DOMException";
		var Error = getBuiltIn("Error");
		var NativeDOMException = getBuiltIn(DOM_EXCEPTION);
		var $DOMException = function DOMException() {
			anInstance(this, DOMExceptionPrototype);
			var argumentsLength = arguments.length;
			var message = normalizeStringArgument(argumentsLength < 1 ? void 0 : arguments[0]);
			var that = new NativeDOMException(message, normalizeStringArgument(argumentsLength < 2 ? void 0 : arguments[1], "Error"));
			var error = new Error(message);
			error.name = DOM_EXCEPTION;
			defineProperty(that, "stack", createPropertyDescriptor(1, clearErrorStack(error.stack, 1)));
			inheritIfRequired(that, this, $DOMException);
			return that;
		};
		var DOMExceptionPrototype = $DOMException.prototype = NativeDOMException.prototype;
		var ERROR_HAS_STACK = "stack" in new Error(DOM_EXCEPTION);
		var DOM_EXCEPTION_HAS_STACK = "stack" in new NativeDOMException(1, 2);
		var descriptor = NativeDOMException && DESCRIPTORS && Object.getOwnPropertyDescriptor(globalThis, DOM_EXCEPTION);
		var BUGGY_DESCRIPTOR = !!descriptor && !(descriptor.writable && descriptor.configurable);
		var FORCED_CONSTRUCTOR = ERROR_HAS_STACK && !BUGGY_DESCRIPTOR && !DOM_EXCEPTION_HAS_STACK;
		$({
			global: true,
			constructor: true,
			forced: IS_PURE || FORCED_CONSTRUCTOR
		}, { DOMException: FORCED_CONSTRUCTOR ? $DOMException : NativeDOMException });
		var PolyfilledDOMException = getBuiltIn(DOM_EXCEPTION);
		var PolyfilledDOMExceptionPrototype = PolyfilledDOMException.prototype;
		if (PolyfilledDOMExceptionPrototype.constructor !== PolyfilledDOMException) {
			if (!IS_PURE) defineProperty(PolyfilledDOMExceptionPrototype, "constructor", createPropertyDescriptor(1, PolyfilledDOMException));
			for (var key in DOMExceptionConstants) if (hasOwn(DOMExceptionConstants, key)) {
				var constant = DOMExceptionConstants[key];
				var constantName = constant.s;
				if (!hasOwn(PolyfilledDOMException, constantName)) defineProperty(PolyfilledDOMException, constantName, createPropertyDescriptor(6, constant.c));
			}
		}
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/set-to-string-tag.js
	var require_set_to_string_tag = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var defineProperty = require_object_define_property().f;
		var hasOwn = require_has_own_property();
		var TO_STRING_TAG = require_well_known_symbol()("toStringTag");
		module.exports = function(target, TAG, STATIC) {
			if (target && !STATIC) target = target.prototype;
			if (target && !hasOwn(target, TO_STRING_TAG)) defineProperty(target, TO_STRING_TAG, {
				configurable: true,
				value: TAG
			});
		};
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/modules/web.dom-exception.to-string-tag.js
	var require_web_dom_exception_to_string_tag = /* @__PURE__ */ __commonJSMin((() => {
		var getBuiltIn = require_get_built_in();
		var setToStringTag = require_set_to_string_tag();
		var DOM_EXCEPTION = "DOMException";
		setToStringTag(getBuiltIn(DOM_EXCEPTION), DOM_EXCEPTION);
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/internals/path.js
	var require_path = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var globalThis = require_global_this();
		module.exports = globalThis;
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/stable/atob.js
	var require_atob$1 = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		require_es_error_to_string();
		require_es_object_to_string();
		require_web_atob();
		require_web_dom_exception_constructor();
		require_web_dom_exception_stack();
		require_web_dom_exception_to_string_tag();
		var path = require_path();
		module.exports = path.atob;
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/actual/atob.js
	var require_atob = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var parent = require_atob$1();
		module.exports = parent;
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/modules/web.btoa.js
	var require_web_btoa = /* @__PURE__ */ __commonJSMin((() => {
		var $ = require_export();
		var globalThis = require_global_this();
		var getBuiltIn = require_get_built_in();
		var uncurryThis = require_function_uncurry_this();
		var call = require_function_call();
		var fails = require_fails();
		var toString = require_to_string();
		var validateArgumentsLength = require_validate_arguments_length();
		var i2c = require_base64_map().i2c;
		var $btoa = getBuiltIn("btoa");
		var $Array = Array;
		var join = uncurryThis([].join);
		var charAt = uncurryThis("".charAt);
		var charCodeAt = uncurryThis("".charCodeAt);
		var BASIC = !!$btoa && !fails(function() {
			return $btoa("hi") !== "aGk=";
		});
		var NO_ARG_RECEIVING_CHECK = BASIC && !fails(function() {
			$btoa();
		});
		var WRONG_ARG_CONVERSION = BASIC && fails(function() {
			return $btoa(null) !== "bnVsbA==";
		});
		var WRONG_ARITY = BASIC && $btoa.length !== 1;
		$({
			global: true,
			bind: true,
			enumerable: true,
			forced: !BASIC || NO_ARG_RECEIVING_CHECK || WRONG_ARG_CONVERSION || WRONG_ARITY
		}, { btoa: function btoa(data) {
			validateArgumentsLength(arguments.length, 1);
			if (BASIC) return call($btoa, globalThis, toString(data));
			var string = toString(data);
			var output = new $Array((string.length + 2) / 3 << 2);
			var outputIndex = 0;
			var position = 0;
			var map = i2c;
			var block, charCode;
			while (charAt(string, position) || (map = "=", position % 1)) {
				charCode = charCodeAt(string, position += 3 / 4);
				if (charCode > 255) throw new (getBuiltIn("DOMException"))("The string contains characters outside of the Latin1 range", "InvalidCharacterError");
				block = block << 8 | charCode;
				output[outputIndex++] = charAt(map, 63 & block >> 8 - position % 1 * 8);
			}
			return join(output, "");
		} });
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/stable/btoa.js
	var require_btoa$1 = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		require_es_error_to_string();
		require_es_object_to_string();
		require_web_btoa();
		require_web_dom_exception_constructor();
		require_web_dom_exception_stack();
		require_web_dom_exception_to_string_tag();
		var path = require_path();
		module.exports = path.btoa;
	}));

// ../../node_modules/.pnpm/core-js@3.51.0/node_modules/core-js/actual/btoa.js
	var require_btoa = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		var parent = require_btoa$1();
		module.exports = parent;
	}));

// globals.js
	var import_atob = require_atob();
	var import_btoa = require_btoa();

// ../discourse/pretty-text/allow-lister.ts
	var allow_lister_exports = /* @__PURE__ */ __exportAll$1({
		DEFAULT_LIST: () => DEFAULT_LIST,
		default: () => AllowLister
	});
	const ALLOWLIST_REGEX = /([^\[]+)(\[([^=]+)(=(.*))?\])?/;
	/**
	* Collects the tags and attributes that sanitized HTML may keep, grouped by
	* the feature that allows them.
	*/
	var AllowLister = class {
		constructor(options) {
			this._enabled = { default: true };
			this._allowedHrefSchemes = options && options.allowedHrefSchemes || [];
			this._allowedIframes = options && options.allowedIframes || [];
			this._rawFeatures = [["default", DEFAULT_LIST]];
			this._cache = null;
			if (options && options.features) Object.keys(options.features).forEach((f) => {
				if (options.features[f]) this._enabled[f] = true;
			});
		}
		allowListFeature(feature, info) {
			this._rawFeatures.push([feature, info]);
		}
		disable(feature) {
			this._enabled[feature] = false;
			this._cache = null;
		}
		enable(feature) {
			this._enabled[feature] = true;
			this._cache = null;
		}
		getAllowList() {
			this._ensureCache();
			return this._cache.allowList;
		}
		getCustom() {
			this._ensureCache();
			return this._cache.custom;
		}
		getAllowedHrefSchemes() {
			return this._allowedHrefSchemes;
		}
		getAllowedIframes() {
			return this._allowedIframes;
		}
		_buildCache() {
			const tagList = {};
			const attrList = {};
			const custom = [];
			this._rawFeatures.forEach(([name, info]) => {
				if (!this._enabled[name]) return;
				if (info.custom) {
					custom.push(info.custom);
					return;
				}
				if (typeof info === "string") info = [info];
				(info || []).forEach((tag) => {
					const classes = tag.split(".");
					const tagWithAttr = classes.shift();
					const m = ALLOWLIST_REGEX.exec(tagWithAttr);
					if (m) {
						const [, tagname, , attr, , val] = m;
						tagList[tagname] = [];
						const attrs = attrList[tagname] = attrList[tagname] || {};
						if (classes.length > 0) attrs["class"] = (attrs["class"] || []).concat(classes);
						if (attr) {
							const attrInfo = attrs[attr] = attrs[attr] || [];
							if (val) attrInfo.push(val);
							else attrs[attr] = ["*"];
						}
					}
				});
			});
			this._cache = {
				custom,
				allowList: {
					tagList,
					attrList
				}
			};
		}
		_ensureCache() {
			if (!this._cache) this._buildCache();
		}
	};
	const DEFAULT_LIST = [
		"a.anchor",
		"a.attachment",
		"a.hashtag",
		"a.mention",
		"a.mention-group",
		"a.onebox",
		`a.inline-onebox`,
		`a.inline-onebox-loading`,
		"a[class=inline-onebox --gh-status-draft]",
		"a[class=inline-onebox --gh-status-open]",
		"a[class=inline-onebox --gh-status-approved]",
		"a[class=inline-onebox --gh-status-changes_requested]",
		"a[class=inline-onebox --gh-status-merged]",
		"a[class=inline-onebox --gh-status-closed]",
		"a[data-bbcode]",
		"a[data-word]",
		"a[name]",
		"a[rel=nofollow]",
		"a[rel=ugc]",
		"a[target=_blank]",
		"a[title]",
		"abbr[title]",
		"aside.quote",
		"aside[data-*]",
		"audio",
		"audio[controls]",
		"audio[preload]",
		"b",
		"big",
		"blockquote",
		"br",
		"code",
		"dd",
		"del",
		"div",
		"div.quote-controls",
		"div.title",
		"div[align]",
		"div[lang]",
		"div[data-*]",
		"div[dir]",
		"dl",
		"dt",
		"em",
		"h1",
		"h2",
		"h3",
		"h4",
		"h5",
		"h6",
		"hr",
		"i",
		"iframe",
		"iframe[frameborder]",
		"iframe[height]",
		"iframe[marginheight]",
		"iframe[marginwidth]",
		"iframe[width]",
		"iframe[allowfullscreen]",
		"iframe[allow]",
		"img[alt]",
		"img[role]",
		"img[height]",
		"img[title]",
		"img[width]",
		"img[data-thumbnail]",
		"ins",
		"kbd",
		"li",
		"mark",
		"ol",
		"ol[reversed]",
		"ol[start]",
		"ol[type]",
		"p",
		"p[lang]",
		"picture",
		"pre",
		"s",
		"small",
		"span[lang]",
		"span.excerpt",
		"div.excerpt",
		"div.video-container",
		"div.video-placeholder-container",
		"div.onebox-placeholder-container",
		"span.placeholder-icon video",
		"span.hashtag",
		"span.mention",
		"strike",
		"strong",
		"sub",
		"sup",
		"source[data-orig-src]",
		"source[type]",
		"track",
		"track[default]",
		"track[label]",
		"track[kind]",
		"track[srclang]",
		"ul",
		"video",
		"video[controls]",
		"video[controlslist]",
		"video[crossorigin]",
		"video[height]",
		"video[loop]",
		"video[muted]",
		"video[playsinline]",
		"video[poster]",
		"video[preload]",
		"video[width]",
		"ruby",
		"ruby[lang]",
		"rb",
		"rb[lang]",
		"rp",
		"rt",
		"rt[lang]"
	];

// ../discourse/pretty-text/emoji/data.ts
	var data_exports = /* @__PURE__ */ __exportAll$1({
		aliases: () => aliases,
		emojiReplacementRegex: () => emojiReplacementRegex,
		emojis: () => emojis,
		replacements: () => replacements,
		tonableEmojis: () => tonableEmojis,
		translations: () => translations
	});
	const emojis = /* @__PURE__ */ new Set([
		"grinning_face",
		"smiley",
		"grinning_face_with_smiling_eyes",
		"grin",
		"laughing",
		"sweat_smile",
		"rofl",
		"joy",
		"slightly_smiling_face",
		"upside_down_face",
		"melting_face",
		"wink",
		"blush",
		"innocent",
		"smiling_face_with_three_hearts",
		"heart_eyes",
		"star_struck",
		"face_blowing_a_kiss",
		"kissing_face",
		"smiling_face",
		"kissing_face_with_closed_eyes",
		"kissing_face_with_smiling_eyes",
		"smiling_face_with_tear",
		"face_savoring_food",
		"face_with_tongue",
		"winking_face_with_tongue",
		"zany_face",
		"squinting_face_with_tongue",
		"money_mouth_face",
		"hugs",
		"face_with_hand_over_mouth",
		"face_with_open_eyes_and_hand_over_mouth",
		"face_with_peeking_eye",
		"shushing_face",
		"thinking",
		"saluting_face",
		"zipper_mouth_face",
		"face_with_raised_eyebrow",
		"neutral_face",
		"expressionless_face",
		"face_without_mouth",
		"dotted_line_face",
		"face_in_clouds",
		"smirking_face",
		"unamused_face",
		"roll_eyes",
		"grimacing",
		"face_exhaling",
		"lying_face",
		"shaking_face",
		"head_shaking_horizontally",
		"head_shaking_vertically",
		"relieved_face",
		"pensive_face",
		"sleepy_face",
		"drooling_face",
		"sleeping_face",
		"face_with_bags_under_eyes",
		"face_with_medical_mask",
		"face_with_thermometer",
		"face_with_head_bandage",
		"nauseated_face",
		"face_vomiting",
		"sneezing_face",
		"hot_face",
		"cold_face",
		"woozy_face",
		"face_with_crossed_out_eyes",
		"face_with_spiral_eyes",
		"exploding_head",
		"cowboy_hat_face",
		"partying_face",
		"disguised_face",
		"smiling_face_with_sunglasses",
		"nerd_face",
		"face_with_monocle",
		"confused",
		"face_with_diagonal_mouth",
		"worried",
		"slightly_frowning_face",
		"frowning",
		"open_mouth",
		"hushed_face",
		"astonished_face",
		"flushed_face",
		"distorted_face",
		"pleading_face",
		"face_holding_back_tears",
		"frowning_face_with_open_mouth",
		"anguished_face",
		"fearful",
		"anxious_face_with_sweat",
		"sad_but_relieved_face",
		"cry",
		"sob",
		"scream",
		"confounded_face",
		"persevering_face",
		"disappointed_face",
		"downcast_face_with_sweat",
		"weary_face",
		"tired_face",
		"yawning_face",
		"face_with_steam_from_nose",
		"enraged_face",
		"angry",
		"face_with_symbols_on_mouth",
		"smiling_face_with_horns",
		"angry_face_with_horns",
		"skull",
		"skull_and_crossbones",
		"poop",
		"clown_face",
		"ogre",
		"goblin",
		"ghost",
		"alien",
		"alien_monster",
		"robot",
		"grinning_cat",
		"grinning_cat_with_smiling_eyes",
		"joy_cat",
		"smiling_cat_with_heart_eyes",
		"cat_with_wry_smile",
		"kissing_cat",
		"weary_cat",
		"crying_cat",
		"pouting_cat",
		"see_no_evil_monkey",
		"hear_no_evil_monkey",
		"speak_no_evil_monkey",
		"love_letter",
		"heart_with_arrow",
		"heart_with_ribbon",
		"sparkling_heart",
		"growing_heart",
		"beating_heart",
		"revolving_hearts",
		"two_hearts",
		"heart_decoration",
		"heart_exclamation",
		"broken_heart",
		"heart_on_fire",
		"mending_heart",
		"heart",
		"pink_heart",
		"orange_heart",
		"yellow_heart",
		"green_heart",
		"blue_heart",
		"light_blue_heart",
		"purple_heart",
		"brown_heart",
		"black_heart",
		"grey_heart",
		"white_heart",
		"kiss_mark",
		"100",
		"anger_symbol",
		"fight_cloud",
		"collision",
		"dizzy",
		"sweat_droplets",
		"dashing_away",
		"hole",
		"speech_balloon",
		"eye_in_speech_bubble",
		"left_speech_bubble",
		"right_anger_bubble",
		"thought_balloon",
		"zzz",
		"waving_hand",
		"raised_back_of_hand",
		"hand_with_fingers_splayed",
		"raised_hand",
		"vulcan_salute",
		"rightwards_hand",
		"leftwards_hand",
		"palm_down_hand",
		"palm_up_hand",
		"leftwards_pushing_hand",
		"rightwards_pushing_hand",
		"ok_hand",
		"pinched_fingers",
		"pinching_hand",
		"victory_hand",
		"crossed_fingers",
		"hand_with_index_finger_and_thumb_crossed",
		"love_you_gesture",
		"sign_of_the_horns",
		"call_me_hand",
		"backhand_index_pointing_left",
		"backhand_index_pointing_right",
		"backhand_index_pointing_up",
		"fu",
		"backhand_index_pointing_down",
		"index_pointing_up",
		"index_pointing_at_the_viewer",
		"+1",
		"-1",
		"raised_fist",
		"oncoming_fist",
		"left_facing_fist",
		"right_facing_fist",
		"clap",
		"raising_hands",
		"heart_hands",
		"open_hands",
		"palms_up_together",
		"handshake",
		"folded_hands",
		"writing_hand",
		"nail_polish",
		"selfie",
		"flexed_biceps",
		"mechanical_arm",
		"mechanical_leg",
		"leg",
		"foot",
		"ear",
		"ear_with_hearing_aid",
		"nose",
		"brain",
		"anatomical_heart",
		"lungs",
		"tooth",
		"bone",
		"eyes",
		"eye",
		"tongue",
		"mouth",
		"biting_lip",
		"baby",
		"child",
		"boy",
		"girl",
		"person",
		"person_blond_hair",
		"man",
		"person_beard",
		"man_beard",
		"woman_beard",
		"man_red_hair",
		"man_curly_hair",
		"man_white_hair",
		"man_bald",
		"woman",
		"woman_red_hair",
		"person_red_hair",
		"woman_curly_hair",
		"person_curly_hair",
		"woman_white_hair",
		"person_white_hair",
		"woman_bald",
		"person_bald",
		"blonde_woman",
		"blonde_man",
		"older_person",
		"old_man",
		"old_woman",
		"person_frowning",
		"man_frowning",
		"woman_frowning",
		"person_pouting",
		"man_pouting",
		"woman_pouting",
		"person_gesturing_no",
		"man_gesturing_no",
		"woman_gesturing_no",
		"person_gesturing_ok",
		"man_gesturing_ok",
		"woman_gesturing_ok",
		"person_tipping_hand",
		"man_tipping_hand",
		"woman_tipping_hand",
		"person_raising_hand",
		"man_raising_hand",
		"woman_raising_hand",
		"deaf_person",
		"deaf_man",
		"deaf_woman",
		"person_bowing",
		"man_bowing",
		"woman_bowing",
		"person_facepalming",
		"man_facepalming",
		"woman_facepalming",
		"person_shrugging",
		"man_shrugging",
		"woman_shrugging",
		"health_worker",
		"man_health_worker",
		"woman_health_worker",
		"student",
		"man_student",
		"woman_student",
		"teacher",
		"man_teacher",
		"woman_teacher",
		"judge",
		"man_judge",
		"woman_judge",
		"farmer",
		"man_farmer",
		"woman_farmer",
		"cook",
		"man_cook",
		"woman_cook",
		"mechanic",
		"man_mechanic",
		"woman_mechanic",
		"factory_worker",
		"man_factory_worker",
		"woman_factory_worker",
		"office_worker",
		"man_office_worker",
		"woman_office_worker",
		"scientist",
		"man_scientist",
		"woman_scientist",
		"technologist",
		"man_technologist",
		"woman_technologist",
		"singer",
		"man_singer",
		"woman_singer",
		"artist",
		"man_artist",
		"woman_artist",
		"pilot",
		"man_pilot",
		"woman_pilot",
		"astronaut",
		"man_astronaut",
		"woman_astronaut",
		"firefighter",
		"man_firefighter",
		"woman_firefighter",
		"police_officer",
		"man_police_officer",
		"woman_police_officer",
		"detective",
		"man_detective",
		"woman_detective",
		"guard",
		"man_guard",
		"woman_guard",
		"ninja",
		"construction_worker",
		"construction_worker_man",
		"construction_worker_woman",
		"person_with_crown",
		"prince",
		"princess",
		"person_wearing_turban",
		"man_wearing_turban",
		"woman_wearing_turban",
		"person_with_skullcap",
		"woman_with_headscarf",
		"person_in_tuxedo",
		"man_in_tuxedo",
		"woman_in_tuxedo",
		"person_with_veil",
		"man_with_veil",
		"woman_with_veil",
		"pregnant_woman",
		"pregnant_man",
		"pregnant_person",
		"breast_feeding",
		"woman_feeding_baby",
		"man_feeding_baby",
		"person_feeding_baby",
		"baby_angel",
		"santa_claus",
		"mrs_claus",
		"mx_claus",
		"superhero",
		"man_superhero",
		"woman_superhero",
		"supervillain",
		"man_supervillain",
		"woman_supervillain",
		"mage",
		"man_mage",
		"woman_mage",
		"fairy",
		"man_fairy",
		"woman_fairy",
		"vampire",
		"man_vampire",
		"woman_vampire",
		"merperson",
		"merman",
		"mermaid",
		"elf",
		"man_elf",
		"woman_elf",
		"genie",
		"man_genie",
		"woman_genie",
		"zombie",
		"man_zombie",
		"woman_zombie",
		"troll",
		"hairy_creature",
		"person_getting_massage",
		"man_getting_massage",
		"woman_getting_massage",
		"person_getting_haircut",
		"man_getting_haircut",
		"woman_getting_haircut",
		"person_walking",
		"man_walking",
		"woman_walking",
		"person_standing",
		"man_standing",
		"woman_standing",
		"person_kneeling",
		"man_kneeling",
		"woman_kneeling",
		"person_with_white_cane",
		"man_with_white_cane",
		"woman_with_white_cane",
		"person_in_motorized_wheelchair",
		"man_in_motorized_wheelchair",
		"woman_in_motorized_wheelchair",
		"person_in_manual_wheelchair",
		"man_in_manual_wheelchair",
		"woman_in_manual_wheelchair",
		"person_running",
		"man_running",
		"woman_running",
		"ballet_dancer",
		"woman_dancing",
		"man_dancing",
		"person_in_suit_levitating",
		"people_with_bunny_ears",
		"men_with_bunny_ears",
		"women_with_bunny_ears",
		"person_in_steamy_room",
		"man_in_steamy_room",
		"woman_in_steamy_room",
		"person_climbing",
		"man_climbing",
		"woman_climbing",
		"person_fencing",
		"horse_racing",
		"skier",
		"snowboarder",
		"person_golfing",
		"man_golfing",
		"woman_golfing",
		"person_surfing",
		"man_surfing",
		"woman_surfing",
		"person_rowing_boat",
		"man_rowing_boat",
		"woman_rowing_boat",
		"person_swimming",
		"man_swimming",
		"woman_swimming",
		"person_bouncing_ball",
		"man_bouncing_ball",
		"woman_bouncing_ball",
		"person_lifting_weights",
		"man_lifting_weights",
		"woman_lifting_weights",
		"person_biking",
		"man_biking",
		"woman_biking",
		"person_mountain_biking",
		"man_mountain_biking",
		"woman_mountain_biking",
		"person_cartwheeling",
		"man_cartwheeling",
		"woman_cartwheeling",
		"people_wrestling",
		"men_wrestling",
		"women_wrestling",
		"person_playing_water_polo",
		"man_playing_water_polo",
		"woman_playing_water_polo",
		"person_playing_handball",
		"man_playing_handball",
		"woman_playing_handball",
		"person_juggling",
		"man_juggling",
		"woman_juggling",
		"person_in_lotus_position",
		"man_in_lotus_position",
		"woman_in_lotus_position",
		"person_taking_bath",
		"person_in_bed",
		"people_holding_hands",
		"women_holding_hands",
		"woman_and_man_holding_hands",
		"men_holding_hands",
		"kiss",
		"kiss_woman_man",
		"kiss_man_man",
		"kiss_woman_woman",
		"couple_with_heart",
		"couple_with_heart",
		"couple_with_heart_man_man",
		"couple_with_heart_woman_woman",
		"family_man_woman_boy",
		"family_man_woman_girl",
		"family_man_woman_girl_boy",
		"family_man_woman_boy_boy",
		"family_man_woman_girl_girl",
		"family_man_man_boy",
		"family_man_man_girl",
		"family_man_man_girl_boy",
		"family_man_man_boy_boy",
		"family_man_man_girl_girl",
		"family_woman_woman_boy",
		"family_woman_woman_girl",
		"family_woman_woman_girl_boy",
		"family_woman_woman_boy_boy",
		"family_woman_woman_girl_girl",
		"family_man_boy",
		"family_man_boy_boy",
		"family_man_girl",
		"family_man_girl_boy",
		"family_man_girl_girl",
		"family_woman_boy",
		"family_woman_boy_boy",
		"family_woman_girl",
		"family_woman_girl_boy",
		"family_woman_girl_girl",
		"speaking_head",
		"bust_in_silhouette",
		"busts_in_silhouette",
		"people_hugging",
		"family",
		"family_adult_adult_child",
		"family_adult_adult_child_child",
		"family_adult_child",
		"family_adult_child_child",
		"footprints",
		"fingerprint",
		"monkey_face",
		"monkey",
		"gorilla",
		"orangutan",
		"dog_face",
		"dog",
		"guide_dog",
		"service_dog",
		"poodle",
		"wolf",
		"fox",
		"raccoon",
		"cat_face",
		"cat",
		"black_cat",
		"lion",
		"tiger_face",
		"tiger",
		"leopard",
		"horse_face",
		"moose",
		"donkey",
		"horse",
		"unicorn",
		"zebra",
		"deer",
		"bison",
		"cow_face",
		"ox",
		"water_buffalo",
		"cow",
		"pig_face",
		"pig",
		"boar",
		"pig_nose",
		"ram",
		"ewe",
		"goat",
		"camel",
		"two_hump_camel",
		"llama",
		"giraffe",
		"elephant",
		"mammoth",
		"rhinoceros",
		"hippopotamus",
		"mouse_face",
		"mouse",
		"rat",
		"hamster",
		"rabbit_face",
		"rabbit",
		"chipmunk",
		"beaver",
		"hedgehog",
		"bat",
		"bear",
		"polar_bear",
		"koala",
		"panda",
		"sloth",
		"otter",
		"skunk",
		"kangaroo",
		"badger",
		"paw_prints",
		"turkey",
		"chicken",
		"rooster",
		"hatching_chick",
		"baby_chick",
		"front_facing_baby_chick",
		"bird",
		"penguin",
		"dove",
		"eagle",
		"duck",
		"swan",
		"owl",
		"dodo",
		"feather",
		"flamingo",
		"peacock",
		"parrot",
		"wing",
		"black_bird",
		"goose",
		"phoenix",
		"frog",
		"crocodile",
		"turtle",
		"lizard",
		"snake",
		"dragon_face",
		"dragon",
		"sauropod",
		"t_rex",
		"spouting_whale",
		"whale",
		"dolphin",
		"orca",
		"seal",
		"fish",
		"tropical_fish",
		"blowfish",
		"shark",
		"octopus",
		"spiral_shell",
		"coral",
		"jellyfish",
		"crab",
		"lobster",
		"shrimp",
		"squid",
		"oyster",
		"snail",
		"butterfly",
		"bug",
		"ant",
		"honeybee",
		"beetle",
		"lady_beetle",
		"cricket",
		"cockroach",
		"spider",
		"spider_web",
		"scorpion",
		"mosquito",
		"fly",
		"worm",
		"microbe",
		"bouquet",
		"cherry_blossom",
		"white_flower",
		"lotus",
		"rosette",
		"rose",
		"wilted_flower",
		"hibiscus",
		"sunflower",
		"blossom",
		"tulip",
		"hyacinth",
		"seedling",
		"potted_plant",
		"evergreen_tree",
		"deciduous_tree",
		"palm_tree",
		"cactus",
		"sheaf_of_rice",
		"herb",
		"shamrock",
		"four_leaf_clover",
		"maple_leaf",
		"fallen_leaf",
		"leaf_fluttering_in_wind",
		"empty_nest",
		"nest_with_eggs",
		"mushroom",
		"leafless_tree",
		"grapes",
		"melon",
		"watermelon",
		"tangerine",
		"lemon",
		"lime",
		"banana",
		"pineapple",
		"mango",
		"red_apple",
		"green_apple",
		"pear",
		"peach",
		"cherries",
		"strawberry",
		"blueberries",
		"kiwi_fruit",
		"tomato",
		"olive",
		"coconut",
		"avocado",
		"eggplant",
		"potato",
		"carrot",
		"ear_of_corn",
		"hot_pepper",
		"bell_pepper",
		"cucumber",
		"leafy_green",
		"broccoli",
		"garlic",
		"onion",
		"peanuts",
		"beans",
		"chestnut",
		"ginger_root",
		"pea_pod",
		"brown_mushroom",
		"root_vegetable",
		"bread",
		"croissant",
		"baguette_bread",
		"flatbread",
		"pretzel",
		"bagel",
		"pancakes",
		"waffle",
		"cheese_wedge",
		"meat_on_bone",
		"poultry_leg",
		"cut_of_meat",
		"bacon",
		"hamburger",
		"french_fries",
		"pizza",
		"hot_dog",
		"sandwich",
		"taco",
		"burrito",
		"tamale",
		"stuffed_flatbread",
		"falafel",
		"egg",
		"cooking",
		"shallow_pan_of_food",
		"pot_of_food",
		"fondue",
		"bowl_with_spoon",
		"green_salad",
		"popcorn",
		"butter",
		"salt",
		"canned_food",
		"bento_box",
		"rice_cracker",
		"rice_ball",
		"cooked_rice",
		"curry_rice",
		"steaming_bowl",
		"spaghetti",
		"roasted_sweet_potato",
		"oden",
		"sushi",
		"fried_shrimp",
		"fish_cake_with_swirl",
		"moon_cake",
		"dango",
		"dumpling",
		"fortune_cookie",
		"takeout_box",
		"soft_ice_cream",
		"shaved_ice",
		"ice_cream",
		"doughnut",
		"cookie",
		"birthday_cake",
		"shortcake",
		"cupcake",
		"pie",
		"chocolate_bar",
		"candy",
		"lollipop",
		"custard",
		"honey_pot",
		"baby_bottle",
		"glass_of_milk",
		"hot_beverage",
		"teapot",
		"teacup_without_handle",
		"sake",
		"bottle_with_popping_cork",
		"wine_glass",
		"cocktail_glass",
		"tropical_drink",
		"beer_mug",
		"clinking_beer_mugs",
		"clinking_glasses",
		"tumbler_glass",
		"pouring_liquid",
		"cup_with_straw",
		"bubble_tea",
		"beverage_box",
		"mate",
		"ice",
		"chopsticks",
		"fork_and_knife_with_plate",
		"fork_and_knife",
		"spoon",
		"kitchen_knife",
		"jar",
		"amphora",
		"globe_showing_europe_africa",
		"globe_showing_americas",
		"globe_showing_asia_australia",
		"globe_with_meridians",
		"world_map",
		"map_of_japan",
		"compass",
		"snow_capped_mountain",
		"mountain",
		"landslide",
		"volcano",
		"mount_fuji",
		"camping",
		"beach_with_umbrella",
		"desert",
		"desert_island",
		"national_park",
		"stadium",
		"classical_building",
		"building_construction",
		"brick",
		"rock",
		"wood",
		"hut",
		"houses",
		"derelict_house",
		"house",
		"house_with_garden",
		"office_building",
		"japanese_post_office",
		"post_office",
		"hospital",
		"bank",
		"hotel",
		"love_hotel",
		"convenience_store",
		"school",
		"department_store",
		"factory",
		"japanese_castle",
		"castle",
		"wedding",
		"tokyo_tower",
		"statue_of_liberty",
		"church",
		"mosque",
		"hindu_temple",
		"synagogue",
		"shinto_shrine",
		"kaaba",
		"fountain",
		"tent",
		"foggy",
		"night_with_stars",
		"cityscape",
		"sunrise_over_mountains",
		"sunrise",
		"cityscape_at_dusk",
		"sunset",
		"bridge_at_night",
		"hot_springs",
		"carousel_horse",
		"playground_slide",
		"ferris_wheel",
		"roller_coaster",
		"barber_pole",
		"circus_tent",
		"locomotive",
		"railway_car",
		"high_speed_train",
		"bullet_train",
		"train",
		"metro",
		"light_rail",
		"station",
		"tram",
		"monorail",
		"mountain_railway",
		"tram_car",
		"bus",
		"oncoming_bus",
		"trolleybus",
		"minibus",
		"ambulance",
		"fire_engine",
		"police_car",
		"oncoming_police_car",
		"taxi",
		"oncoming_taxi",
		"automobile",
		"oncoming_automobile",
		"sport_utility_vehicle",
		"pickup_truck",
		"delivery_truck",
		"articulated_lorry",
		"tractor",
		"racing_car",
		"motorcycle",
		"motor_scooter",
		"manual_wheelchair",
		"motorized_wheelchair",
		"auto_rickshaw",
		"bicycle",
		"kick_scooter",
		"skateboard",
		"roller_skate",
		"bus_stop",
		"motorway",
		"railway_track",
		"oil_drum",
		"fuel_pump",
		"wheel",
		"police_car_light",
		"horizontal_traffic_light",
		"vertical_traffic_light",
		"stop_sign",
		"construction",
		"anchor",
		"ring_buoy",
		"sailboat",
		"canoe",
		"speedboat",
		"passenger_ship",
		"ferry",
		"motor_boat",
		"ship",
		"airplane",
		"small_airplane",
		"airplane_departure",
		"airplane_arrival",
		"parachute",
		"seat",
		"helicopter",
		"suspension_railway",
		"mountain_cableway",
		"aerial_tramway",
		"satellite",
		"rocket",
		"flying_saucer",
		"bellhop_bell",
		"luggage",
		"hourglass_done",
		"hourglass_not_done",
		"watch",
		"alarm_clock",
		"stopwatch",
		"timer_clock",
		"mantelpiece_clock",
		"twelve_o_clock",
		"twelve_thirty",
		"one_o_clock",
		"one_thirty",
		"two_o_clock",
		"two_thirty",
		"three_o_clock",
		"three_thirty",
		"four_o_clock",
		"four_thirty",
		"five_o_clock",
		"five_thirty",
		"six_o_clock",
		"six_thirty",
		"seven_o_clock",
		"seven_thirty",
		"eight_o_clock",
		"eight_thirty",
		"nine_o_clock",
		"nine_thirty",
		"ten_o_clock",
		"ten_thirty",
		"eleven_o_clock",
		"eleven_thirty",
		"new_moon",
		"waxing_crescent_moon",
		"first_quarter_moon",
		"waxing_gibbous_moon",
		"full_moon",
		"waning_gibbous_moon",
		"last_quarter_moon",
		"waning_crescent_moon",
		"crescent_moon",
		"new_moon_face",
		"first_quarter_moon_face",
		"last_quarter_moon_face",
		"thermometer",
		"sun",
		"full_moon_face",
		"sun_with_face",
		"ringed_planet",
		"star",
		"glowing_star",
		"shooting_star",
		"milky_way",
		"cloud",
		"sun_behind_cloud",
		"cloud_with_lightning_and_rain",
		"sun_behind_small_cloud",
		"sun_behind_large_cloud",
		"sun_behind_rain_cloud",
		"cloud_with_rain",
		"cloud_with_snow",
		"cloud_with_lightning",
		"tornado",
		"fog",
		"wind_face",
		"cyclone",
		"rainbow",
		"closed_umbrella",
		"umbrella",
		"umbrella_with_rain_drops",
		"umbrella_on_ground",
		"high_voltage",
		"snowflake",
		"snowman",
		"snowman_without_snow",
		"comet",
		"fire",
		"droplet",
		"ocean",
		"jack_o_lantern",
		"christmas_tree",
		"fireworks",
		"sparkler",
		"firecracker",
		"sparkles",
		"balloon",
		"tada",
		"confetti_ball",
		"tanabata_tree",
		"pine_decoration",
		"japanese_dolls",
		"carp_streamer",
		"wind_chime",
		"moon_viewing_ceremony",
		"red_envelope",
		"ribbon",
		"wrapped_gift",
		"reminder_ribbon",
		"admission_tickets",
		"ticket",
		"military_medal",
		"trophy",
		"sports_medal",
		"1st_place_medal",
		"2nd_place_medal",
		"3rd_place_medal",
		"soccer_ball",
		"baseball",
		"softball",
		"basketball",
		"volleyball",
		"american_football",
		"rugby_football",
		"tennis",
		"flying_disc",
		"bowling",
		"cricket_game",
		"field_hockey",
		"ice_hockey",
		"lacrosse",
		"ping_pong",
		"badminton",
		"boxing_glove",
		"martial_arts_uniform",
		"goal_net",
		"in_hole",
		"ice_skate",
		"fishing_pole",
		"diving_mask",
		"running_shirt",
		"skis",
		"sled",
		"curling_stone",
		"bullseye",
		"yoyo",
		"kite",
		"water_pistol",
		"pool_8_ball",
		"crystal_ball",
		"magic_wand",
		"video_game",
		"joystick",
		"slot_machine",
		"game_die",
		"puzzle_piece",
		"teddy_bear",
		"piñata",
		"mirror_ball",
		"nesting_dolls",
		"spade_suit",
		"heart_suit",
		"diamond_suit",
		"club_suit",
		"chess_pawn",
		"joker",
		"mahjong_red_dragon",
		"flower_playing_cards",
		"performing_arts",
		"framed_picture",
		"artist_palette",
		"thread",
		"sewing_needle",
		"yarn",
		"knot",
		"glasses",
		"sunglasses",
		"goggles",
		"lab_coat",
		"safety_vest",
		"necktie",
		"t_shirt",
		"jeans",
		"scarf",
		"gloves",
		"coat",
		"socks",
		"dress",
		"kimono",
		"sari",
		"one_piece_swimsuit",
		"briefs",
		"shorts",
		"bikini",
		"woman_s_clothes",
		"folding_hand_fan",
		"purse",
		"handbag",
		"clutch_bag",
		"shopping_bags",
		"backpack",
		"thong_sandal",
		"man_s_shoe",
		"running_shoe",
		"hiking_boot",
		"flat_shoe",
		"high_heeled_shoe",
		"woman_s_sandal",
		"ballet_shoes",
		"woman_s_boot",
		"hair_pick",
		"crown",
		"woman_s_hat",
		"top_hat",
		"graduation_cap",
		"billed_cap",
		"military_helmet",
		"rescue_worker_s_helmet",
		"prayer_beads",
		"lipstick",
		"ring",
		"gem_stone",
		"muted_speaker",
		"speaker_low_volume",
		"speaker_medium_volume",
		"speaker_high_volume",
		"loudspeaker",
		"megaphone",
		"postal_horn",
		"bell",
		"bell_with_slash",
		"musical_score",
		"musical_note",
		"musical_notes",
		"studio_microphone",
		"level_slider",
		"control_knobs",
		"microphone",
		"headphone",
		"radio",
		"saxophone",
		"trumpet",
		"trombone",
		"accordion",
		"guitar",
		"musical_keyboard",
		"violin",
		"banjo",
		"drum",
		"long_drum",
		"maracas",
		"flute",
		"harp",
		"mobile_phone",
		"mobile_phone_with_arrow",
		"telephone",
		"telephone_receiver",
		"pager",
		"fax_machine",
		"battery",
		"low_battery",
		"electric_plug",
		"laptop",
		"desktop_computer",
		"printer",
		"keyboard",
		"computer_mouse",
		"trackball",
		"computer_disk",
		"floppy_disk",
		"optical_disk",
		"dvd",
		"abacus",
		"movie_camera",
		"film_frames",
		"film_projector",
		"clapper_board",
		"television",
		"camera",
		"camera_with_flash",
		"video_camera",
		"videocassette",
		"magnifying_glass_tilted_left",
		"magnifying_glass_tilted_right",
		"candle",
		"light_bulb",
		"flashlight",
		"red_paper_lantern",
		"diya_lamp",
		"notebook_with_decorative_cover",
		"closed_book",
		"open_book",
		"green_book",
		"blue_book",
		"orange_book",
		"books",
		"notebook",
		"ledger",
		"page_with_curl",
		"scroll",
		"page_facing_up",
		"newspaper",
		"rolled_up_newspaper",
		"bookmark_tabs",
		"bookmark",
		"label",
		"coin",
		"money_bag",
		"treasure_chest",
		"yen_banknote",
		"dollar_banknote",
		"euro_banknote",
		"pound_banknote",
		"money_with_wings",
		"credit_card",
		"receipt",
		"chart_increasing_with_yen",
		"envelope",
		"e_mail",
		"incoming_envelope",
		"envelope_with_arrow",
		"outbox_tray",
		"inbox_tray",
		"package",
		"closed_mailbox_with_raised_flag",
		"closed_mailbox_with_lowered_flag",
		"open_mailbox_with_raised_flag",
		"open_mailbox_with_lowered_flag",
		"postbox",
		"ballot_box_with_ballot",
		"pencil",
		"black_nib",
		"fountain_pen",
		"pen",
		"paintbrush",
		"crayon",
		"memo",
		"briefcase",
		"file_folder",
		"open_file_folder",
		"card_index_dividers",
		"date",
		"tear_off_calendar",
		"spiral_notepad",
		"spiral_calendar",
		"card_index",
		"chart_increasing",
		"chart_decreasing",
		"bar_chart",
		"clipboard",
		"pushpin",
		"round_pushpin",
		"paperclip",
		"linked_paperclips",
		"straight_ruler",
		"triangular_ruler",
		"scissors",
		"card_file_box",
		"file_cabinet",
		"wastebasket",
		"locked",
		"unlocked",
		"locked_with_pen",
		"locked_with_key",
		"key",
		"old_key",
		"hammer",
		"axe",
		"pick",
		"hammer_and_pick",
		"hammer_and_wrench",
		"dagger",
		"crossed_swords",
		"bomb",
		"boomerang",
		"bow_and_arrow",
		"shield",
		"carpentry_saw",
		"wrench",
		"screwdriver",
		"nut_and_bolt",
		"gear",
		"clamp",
		"balance_scale",
		"white_cane",
		"link",
		"broken_chain",
		"chains",
		"hook",
		"toolbox",
		"magnet",
		"ladder",
		"shovel",
		"alembic",
		"test_tube",
		"petri_dish",
		"dna",
		"microscope",
		"telescope",
		"satellite_antenna",
		"syringe",
		"drop_of_blood",
		"pill",
		"adhesive_bandage",
		"crutch",
		"stethoscope",
		"x_ray",
		"door",
		"elevator",
		"mirror",
		"window",
		"bed",
		"couch_and_lamp",
		"chair",
		"toilet",
		"plunger",
		"shower",
		"bathtub",
		"mouse_trap",
		"razor",
		"lotion_bottle",
		"safety_pin",
		"broom",
		"basket",
		"roll_of_paper",
		"bucket",
		"soap",
		"bubbles",
		"toothbrush",
		"sponge",
		"fire_extinguisher",
		"shopping_cart",
		"cigarette",
		"coffin",
		"headstone",
		"funeral_urn",
		"nazar_amulet",
		"hamsa",
		"moai",
		"placard",
		"identification_card",
		"atm_sign",
		"litter_in_bin_sign",
		"potable_water",
		"wheelchair_symbol",
		"men_s_room",
		"women_s_room",
		"restroom",
		"baby_symbol",
		"water_closet",
		"passport_control",
		"customs",
		"baggage_claim",
		"left_luggage",
		"warning",
		"children_crossing",
		"no_entry",
		"prohibited",
		"no_bicycles",
		"no_smoking",
		"no_littering",
		"non_potable_water",
		"no_pedestrians",
		"no_mobile_phones",
		"no_one_under_eighteen",
		"radioactive",
		"biohazard",
		"up_arrow",
		"up_right_arrow",
		"right_arrow",
		"down_right_arrow",
		"down_arrow",
		"down_left_arrow",
		"left_arrow",
		"up_left_arrow",
		"up_down_arrow",
		"left_right_arrow",
		"right_arrow_curving_left",
		"left_arrow_curving_right",
		"right_arrow_curving_up",
		"right_arrow_curving_down",
		"clockwise_vertical_arrows",
		"counterclockwise_arrows_button",
		"back_arrow",
		"end_arrow",
		"on_arrow",
		"soon_arrow",
		"top_arrow",
		"place_of_worship",
		"atom_symbol",
		"om",
		"star_of_david",
		"wheel_of_dharma",
		"yin_yang",
		"latin_cross",
		"orthodox_cross",
		"star_and_crescent",
		"peace_symbol",
		"menorah",
		"dotted_six_pointed_star",
		"khanda",
		"aries",
		"taurus",
		"gemini",
		"cancer",
		"leo",
		"virgo",
		"libra",
		"scorpio",
		"sagittarius",
		"capricorn",
		"aquarius",
		"pisces",
		"ophiuchus",
		"shuffle_tracks_button",
		"repeat_button",
		"repeat_single_button",
		"play_button",
		"fast_forward_button",
		"next_track_button",
		"play_or_pause_button",
		"reverse_button",
		"fast_reverse_button",
		"last_track_button",
		"upwards_button",
		"fast_up_button",
		"downwards_button",
		"fast_down_button",
		"pause_button",
		"stop_button",
		"record_button",
		"eject_button",
		"cinema",
		"dim_button",
		"bright_button",
		"antenna_bars",
		"wireless",
		"vibration_mode",
		"mobile_phone_off",
		"female_sign",
		"male_sign",
		"transgender_symbol",
		"multiply",
		"plus",
		"minus",
		"divide",
		"heavy_equals_sign",
		"infinity",
		"double_exclamation_mark",
		"exclamation_question_mark",
		"red_question_mark",
		"white_question_mark",
		"white_exclamation_mark",
		"red_exclamation_mark",
		"wavy_dash",
		"currency_exchange",
		"heavy_dollar_sign",
		"medical_symbol",
		"recycling_symbol",
		"fleur_de_lis",
		"trident_emblem",
		"name_badge",
		"japanese_symbol_for_beginner",
		"hollow_red_circle",
		"white_check_mark",
		"check_box_with_check",
		"check_mark",
		"cross_mark",
		"cross_mark_button",
		"curly_loop",
		"double_curly_loop",
		"part_alternation_mark",
		"eight_spoked_asterisk",
		"eight_pointed_star",
		"sparkle",
		"copyright",
		"registered",
		"trade_mark",
		"splatter",
		"hash",
		"asterisk",
		"zero",
		"one",
		"two",
		"three",
		"four",
		"five",
		"six",
		"seven",
		"eight",
		"nine",
		"ten",
		"input_latin_uppercase",
		"input_latin_lowercase",
		"1234",
		"input_symbols",
		"input_latin_letters",
		"a_button_blood_type",
		"ab_button_blood_type",
		"b_button_blood_type",
		"cl_button",
		"cool_button",
		"free_button",
		"information_source",
		"id_button",
		"circled_m",
		"new_button",
		"ng_button",
		"o_button_blood_type",
		"ok_button",
		"p_button",
		"sos_button",
		"up_button",
		"vs_button",
		"japanese_here_button",
		"japanese_service_charge_button",
		"japanese_monthly_amount_button",
		"japanese_not_free_of_charge_button",
		"japanese_reserved_button",
		"japanese_bargain_button",
		"japanese_discount_button",
		"japanese_free_of_charge_button",
		"japanese_prohibited_button",
		"japanese_acceptable_button",
		"japanese_application_button",
		"japanese_passing_grade_button",
		"japanese_vacancy_button",
		"japanese_congratulations_button",
		"japanese_secret_button",
		"japanese_open_for_business_button",
		"japanese_no_vacancy_button",
		"red_circle",
		"orange_circle",
		"yellow_circle",
		"green_circle",
		"blue_circle",
		"purple_circle",
		"brown_circle",
		"black_circle",
		"white_circle",
		"red_square",
		"orange_square",
		"yellow_square",
		"green_square",
		"blue_square",
		"purple_square",
		"brown_square",
		"black_large_square",
		"white_large_square",
		"black_medium_square",
		"white_medium_square",
		"black_medium_small_square",
		"white_medium_small_square",
		"black_small_square",
		"white_small_square",
		"large_orange_diamond",
		"large_blue_diamond",
		"small_orange_diamond",
		"small_blue_diamond",
		"red_triangle_pointed_up",
		"red_triangle_pointed_down",
		"diamond_with_a_dot",
		"radio_button",
		"white_square_button",
		"black_square_button",
		"chequered_flag",
		"triangular_flag",
		"crossed_flags",
		"black_flag",
		"white_flag",
		"rainbow_flag",
		"transgender_flag",
		"pirate_flag",
		"ascension_island",
		"andorra",
		"united_arab_emirates",
		"afghanistan",
		"antigua_barbuda",
		"anguilla",
		"albania",
		"armenia",
		"angola",
		"antarctica",
		"argentina",
		"american_samoa",
		"austria",
		"australia",
		"aruba",
		"åland_islands",
		"azerbaijan",
		"bosnia_herzegovina",
		"barbados",
		"bangladesh",
		"belgium",
		"burkina_faso",
		"bulgaria",
		"bahrain",
		"burundi",
		"benin",
		"st_barthelemy",
		"bermuda",
		"brunei",
		"bolivia",
		"caribbean_netherlands",
		"brazil",
		"bahamas",
		"bhutan",
		"bouvet_island",
		"botswana",
		"belarus",
		"belize",
		"canada",
		"cocos_keeling_islands",
		"congo_kinshasa",
		"central_african_republic",
		"congo_brazzaville",
		"switzerland",
		"côte_d_ivoire",
		"cook_islands",
		"chile",
		"cameroon",
		"china",
		"colombia",
		"clipperton_island",
		"costa_rica",
		"cuba",
		"cape_verde",
		"curaçao",
		"christmas_island",
		"cyprus",
		"czechia",
		"germany",
		"diego_garcia",
		"djibouti",
		"denmark",
		"dominica",
		"dominican_republic",
		"algeria",
		"ceuta_melilla",
		"ecuador",
		"estonia",
		"egypt",
		"western_sahara",
		"eritrea",
		"spain",
		"ethiopia",
		"european_union",
		"finland",
		"fiji",
		"falkland_islands",
		"micronesia",
		"faroe_islands",
		"france",
		"gabon",
		"united_kingdom",
		"grenada",
		"georgia",
		"french_guiana",
		"guernsey",
		"ghana",
		"gibraltar",
		"greenland",
		"gambia",
		"guinea",
		"guadeloupe",
		"equatorial_guinea",
		"greece",
		"south_georgia_south_sandwich_islands",
		"guatemala",
		"guam",
		"guinea_bissau",
		"guyana",
		"hong_kong_sar_china",
		"heard_mcdonald_islands",
		"honduras",
		"croatia",
		"haiti",
		"hungary",
		"canary_islands",
		"indonesia",
		"ireland",
		"israel",
		"isle_of_man",
		"india",
		"british_indian_ocean_territory",
		"iraq",
		"iran",
		"iceland",
		"italy",
		"jersey",
		"jamaica",
		"jordan",
		"japan",
		"kenya",
		"kyrgyzstan",
		"cambodia",
		"kiribati",
		"comoros",
		"st_kitts_nevis",
		"north_korea",
		"south_korea",
		"kuwait",
		"cayman_islands",
		"kazakhstan",
		"laos",
		"lebanon",
		"st_lucia",
		"liechtenstein",
		"sri_lanka",
		"liberia",
		"lesotho",
		"lithuania",
		"luxembourg",
		"latvia",
		"libya",
		"morocco",
		"monaco",
		"moldova",
		"montenegro",
		"st_martin",
		"madagascar",
		"marshall_islands",
		"north_macedonia",
		"mali",
		"myanmar_burma",
		"mongolia",
		"macao_sar_china",
		"northern_mariana_islands",
		"martinique",
		"mauritania",
		"montserrat",
		"malta",
		"mauritius",
		"maldives",
		"malawi",
		"mexico",
		"malaysia",
		"mozambique",
		"namibia",
		"new_caledonia",
		"niger",
		"norfolk_island",
		"nigeria",
		"nicaragua",
		"netherlands",
		"norway",
		"nepal",
		"nauru",
		"niue",
		"new_zealand",
		"oman",
		"panama",
		"peru",
		"french_polynesia",
		"papua_new_guinea",
		"philippines",
		"pakistan",
		"poland",
		"st_pierre_miquelon",
		"pitcairn_islands",
		"puerto_rico",
		"palestinian_territories",
		"portugal",
		"palau",
		"paraguay",
		"qatar",
		"reunion",
		"romania",
		"serbia",
		"russia",
		"rwanda",
		"saudi_arabia",
		"solomon_islands",
		"seychelles",
		"sudan",
		"sweden",
		"singapore",
		"st_helena",
		"slovenia",
		"svalbard_jan_mayen",
		"slovakia",
		"sierra_leone",
		"san_marino",
		"senegal",
		"somalia",
		"suriname",
		"south_sudan",
		"sao_tome_principe",
		"el_salvador",
		"sint_maarten",
		"syria",
		"eswatini",
		"tristan_da_cunha",
		"turks_caicos_islands",
		"chad",
		"french_southern_territories",
		"togo",
		"thailand",
		"tajikistan",
		"tokelau",
		"timor_leste",
		"turkmenistan",
		"tunisia",
		"tonga",
		"türkiye",
		"trinidad_tobago",
		"tuvalu",
		"taiwan",
		"tanzania",
		"ukraine",
		"uganda",
		"us_outlying_islands",
		"united_nations",
		"united_states",
		"uruguay",
		"uzbekistan",
		"vatican_city",
		"st_vincent_grenadines",
		"venezuela",
		"british_virgin_islands",
		"us_virgin_islands",
		"vietnam",
		"vanuatu",
		"wallis_futuna",
		"samoa",
		"kosovo",
		"yemen",
		"mayotte",
		"south_africa",
		"zambia",
		"zimbabwe",
		"england",
		"scotland",
		"wales"
	]);
	const tonableEmojis = [
		"waving_hand",
		"raised_back_of_hand",
		"hand_with_fingers_splayed",
		"raised_hand",
		"vulcan_salute",
		"rightwards_hand",
		"leftwards_hand",
		"palm_down_hand",
		"palm_up_hand",
		"leftwards_pushing_hand",
		"rightwards_pushing_hand",
		"ok_hand",
		"pinched_fingers",
		"pinching_hand",
		"victory_hand",
		"crossed_fingers",
		"hand_with_index_finger_and_thumb_crossed",
		"love_you_gesture",
		"sign_of_the_horns",
		"call_me_hand",
		"backhand_index_pointing_left",
		"backhand_index_pointing_right",
		"backhand_index_pointing_up",
		"fu",
		"backhand_index_pointing_down",
		"index_pointing_up",
		"index_pointing_at_the_viewer",
		"+1",
		"-1",
		"raised_fist",
		"oncoming_fist",
		"left_facing_fist",
		"right_facing_fist",
		"clap",
		"raising_hands",
		"heart_hands",
		"open_hands",
		"palms_up_together",
		"handshake",
		"folded_hands",
		"writing_hand",
		"nail_polish",
		"selfie",
		"flexed_biceps",
		"leg",
		"foot",
		"ear",
		"ear_with_hearing_aid",
		"nose",
		"baby",
		"child",
		"boy",
		"girl",
		"person",
		"person_blond_hair",
		"man",
		"person_beard",
		"man_beard",
		"woman_beard",
		"man_red_hair",
		"man_curly_hair",
		"man_white_hair",
		"man_bald",
		"woman",
		"woman_red_hair",
		"person_red_hair",
		"woman_curly_hair",
		"person_curly_hair",
		"woman_white_hair",
		"person_white_hair",
		"woman_bald",
		"person_bald",
		"blonde_woman",
		"blonde_man",
		"older_person",
		"old_man",
		"old_woman",
		"person_frowning",
		"man_frowning",
		"woman_frowning",
		"person_pouting",
		"man_pouting",
		"woman_pouting",
		"person_gesturing_no",
		"man_gesturing_no",
		"woman_gesturing_no",
		"person_gesturing_ok",
		"man_gesturing_ok",
		"woman_gesturing_ok",
		"person_tipping_hand",
		"man_tipping_hand",
		"woman_tipping_hand",
		"person_raising_hand",
		"man_raising_hand",
		"woman_raising_hand",
		"deaf_person",
		"deaf_man",
		"deaf_woman",
		"person_bowing",
		"man_bowing",
		"woman_bowing",
		"person_facepalming",
		"man_facepalming",
		"woman_facepalming",
		"person_shrugging",
		"man_shrugging",
		"woman_shrugging",
		"health_worker",
		"man_health_worker",
		"woman_health_worker",
		"student",
		"man_student",
		"woman_student",
		"teacher",
		"man_teacher",
		"woman_teacher",
		"judge",
		"man_judge",
		"woman_judge",
		"farmer",
		"man_farmer",
		"woman_farmer",
		"cook",
		"man_cook",
		"woman_cook",
		"mechanic",
		"man_mechanic",
		"woman_mechanic",
		"factory_worker",
		"man_factory_worker",
		"woman_factory_worker",
		"office_worker",
		"man_office_worker",
		"woman_office_worker",
		"scientist",
		"man_scientist",
		"woman_scientist",
		"technologist",
		"man_technologist",
		"woman_technologist",
		"singer",
		"man_singer",
		"woman_singer",
		"artist",
		"man_artist",
		"woman_artist",
		"pilot",
		"man_pilot",
		"woman_pilot",
		"astronaut",
		"man_astronaut",
		"woman_astronaut",
		"firefighter",
		"man_firefighter",
		"woman_firefighter",
		"police_officer",
		"man_police_officer",
		"woman_police_officer",
		"detective",
		"man_detective",
		"woman_detective",
		"guard",
		"man_guard",
		"woman_guard",
		"ninja",
		"construction_worker",
		"construction_worker_man",
		"construction_worker_woman",
		"person_with_crown",
		"prince",
		"princess",
		"person_wearing_turban",
		"man_wearing_turban",
		"woman_wearing_turban",
		"person_with_skullcap",
		"woman_with_headscarf",
		"person_in_tuxedo",
		"man_in_tuxedo",
		"woman_in_tuxedo",
		"person_with_veil",
		"man_with_veil",
		"woman_with_veil",
		"pregnant_woman",
		"pregnant_man",
		"pregnant_person",
		"breast_feeding",
		"woman_feeding_baby",
		"man_feeding_baby",
		"person_feeding_baby",
		"baby_angel",
		"santa_claus",
		"mrs_claus",
		"mx_claus",
		"superhero",
		"man_superhero",
		"woman_superhero",
		"supervillain",
		"man_supervillain",
		"woman_supervillain",
		"mage",
		"man_mage",
		"woman_mage",
		"fairy",
		"man_fairy",
		"woman_fairy",
		"vampire",
		"man_vampire",
		"woman_vampire",
		"merperson",
		"merman",
		"mermaid",
		"elf",
		"man_elf",
		"woman_elf",
		"person_getting_massage",
		"man_getting_massage",
		"woman_getting_massage",
		"person_getting_haircut",
		"man_getting_haircut",
		"woman_getting_haircut",
		"person_walking",
		"man_walking",
		"woman_walking",
		"person_standing",
		"man_standing",
		"woman_standing",
		"person_kneeling",
		"man_kneeling",
		"woman_kneeling",
		"person_with_white_cane",
		"man_with_white_cane",
		"woman_with_white_cane",
		"person_in_motorized_wheelchair",
		"man_in_motorized_wheelchair",
		"woman_in_motorized_wheelchair",
		"person_in_manual_wheelchair",
		"man_in_manual_wheelchair",
		"woman_in_manual_wheelchair",
		"person_running",
		"man_running",
		"woman_running",
		"ballet_dancer",
		"woman_dancing",
		"man_dancing",
		"person_in_suit_levitating",
		"person_in_steamy_room",
		"man_in_steamy_room",
		"woman_in_steamy_room",
		"person_climbing",
		"man_climbing",
		"woman_climbing",
		"horse_racing",
		"snowboarder",
		"person_golfing",
		"man_golfing",
		"woman_golfing",
		"person_surfing",
		"man_surfing",
		"woman_surfing",
		"person_rowing_boat",
		"man_rowing_boat",
		"woman_rowing_boat",
		"person_swimming",
		"man_swimming",
		"woman_swimming",
		"person_bouncing_ball",
		"man_bouncing_ball",
		"woman_bouncing_ball",
		"person_lifting_weights",
		"man_lifting_weights",
		"woman_lifting_weights",
		"person_biking",
		"man_biking",
		"woman_biking",
		"person_mountain_biking",
		"man_mountain_biking",
		"woman_mountain_biking",
		"person_cartwheeling",
		"man_cartwheeling",
		"woman_cartwheeling",
		"person_playing_water_polo",
		"man_playing_water_polo",
		"woman_playing_water_polo",
		"person_playing_handball",
		"man_playing_handball",
		"woman_playing_handball",
		"person_juggling",
		"man_juggling",
		"woman_juggling",
		"person_in_lotus_position",
		"man_in_lotus_position",
		"woman_in_lotus_position",
		"person_taking_bath",
		"person_in_bed",
		"women_holding_hands",
		"woman_and_man_holding_hands",
		"men_holding_hands",
		"kiss",
		"kiss_woman_man",
		"kiss_man_man",
		"kiss_woman_woman",
		"couple_with_heart",
		"couple_with_heart_man_man",
		"couple_with_heart_woman_woman"
	];
	const aliases = {
		x_ray: ["xray"],
		right_anger_bubble: ["anger_right"],
		ballot_box: ["ballot_box_with_ballot"],
		man_bouncing_ball: ["basketball_man"],
		person_bouncing_ball: ["person_with_ball", "basketball_player"],
		bellhop_bell: ["bellhop"],
		biohazard: ["biohazard_sign"],
		bow_and_arrow: ["archery"],
		spiral_calendar: ["calendar_spiral", "spiral_calendar_pad"],
		card_file_box: ["card_box"],
		champagne: ["bottle_with_popping_cork"],
		cheese: ["cheese_wedge"],
		cityscape_at_dusk: ["city_sunset", "city_dusk"],
		couch_and_lamp: ["couch"],
		crayon: ["lower_left_crayon"],
		cricket_game: ["cricket_bat_and_ball", "cricket_bat_ball"],
		latin_cross: ["cross"],
		dagger: ["dagger_knife"],
		desktop_computer: ["desktop"],
		card_index_dividers: ["dividers"],
		dove: ["dove_of_peace"],
		footprints: ["feet"],
		fire: ["flame"],
		black_flag: ["flag_black", "waving_black_flag"],
		white_flag: ["flag_white", "waving_white_flag"],
		framed_picture: ["frame_photo", "frame_with_picture"],
		hammer_and_pick: ["hammer_pick"],
		houses: ["homes", "house_buildings"],
		hotdog: ["hot_dog"],
		derelict_house: ["house_abandoned", "derelict_house_building"],
		desert_island: ["island"],
		old_key: ["key2"],
		person_lifting_weights: ["lifter", "weight_lifter"],
		military_medal: ["medal_military"],
		sports_medal: ["medal_sports", "medal"],
		sign_of_the_horns: ["metal"],
		fu: ["middle_finger", "reversed_hand_with_middle_finger_extended"],
		motorcycle: ["racing_motorcycle"],
		mountain_snow: ["snow_capped_mountain"],
		spiral_notepad: ["notepad_spiral", "spiral_note_pad"],
		oil_drum: ["oil"],
		old_woman: ["grandma", "older_woman"],
		old_man: ["older_man", "grandpa"],
		paintbrush: ["lower_left_paintbrush"],
		paperclips: ["linked_paperclips"],
		pause_button: ["double_vertical_bar"],
		peace_symbol: ["peace"],
		fountain_pen: ["pen_fountain", "lower_left_fountain_pen"],
		ping_pong: ["table_tennis"],
		place_of_worship: ["worship_symbol"],
		poop: [
			"poo",
			"shit",
			"pile_of_poo",
			"hankey"
		],
		radioactive: ["radioactive_sign"],
		railway_track: ["railroad_track"],
		robot: ["robot_face"],
		skull: ["skeleton"],
		skull_and_crossbones: ["skull_crossbones"],
		speaking_head: ["speaking_head_in_silhouette"],
		man_detective: [
			"spy",
			"sleuth_or_spy",
			"male_detective"
		],
		thinking: ["thinking_face"],
		cloud_with_lightning_and_rain: ["thunder_cloud_rain", "thunder_cloud_and_rain"],
		tickets: ["admission_tickets"],
		next_track_button: ["track_next", "next_track"],
		unicorn: ["unicorn_face"],
		funeral_urn: ["urn"],
		sun_behind_large_cloud: ["white_sun_cloud", "white_sun_behind_cloud"],
		sun_behind_rain_cloud: ["white_sun_rain_cloud", "white_sun_behind_cloud_with_rain"],
		sun_behind_cloud: ["partly_sunny"],
		sun_behind_small_cloud: ["white_sun_small_cloud", "white_sun_with_small_cloud"],
		umbrella: ["umbrella2", "open_umbrella"],
		hammer_and_wrench: ["tools"],
		face_with_thermometer: ["thermometer_face"],
		timer_clock: ["timer"],
		slightly_smiling_face: ["slightly_smiling", "slight_smile"],
		upside_down_face: ["upside_down"],
		money_mouth_face: ["money_mouth"],
		nerd_face: ["nerd"],
		hugs: [
			"hugging",
			"hugging_face",
			"smiling_face_with_open_hands"
		],
		roll_eyes: ["face_with_rolling_eyes", "rolling_eyes"],
		slightly_frowning_face: ["slight_frown"],
		frowning: [
			"frowning_face",
			"frowning2",
			"white_frowning_face"
		],
		zipper_mouth_face: ["zipper_mouth"],
		face_with_head_bandage: ["head_bandage"],
		hand_with_fingers_splayed: ["raised_hand_with_fingers_splayed", "hand_splayed"],
		raised_hand: ["hand"],
		vulcan_salute: ["vulcan", "raised_hand_with_part_between_middle_and_ring_fingers"],
		police_officer: ["policeman", "cop"],
		man_walking: ["walking_man"],
		person_walking: ["walking"],
		man_bowing: ["bow", "bowing_man"],
		passenger_ship: ["cruise_ship"],
		motor_boat: ["motorboat", "boat"],
		flight_arrival: ["airplane_arriving"],
		flight_departure: ["airplane_departure"],
		small_airplane: ["airplane_small"],
		racing_car: ["race_car"],
		family_man_woman_boy_boy: ["family_man_woman_boys"],
		family_man_woman_girl_girl: ["family_man_woman_girls"],
		family_woman_woman_boy: ["family_women_boy"],
		family_woman_woman_girl: ["family_women_girl"],
		family_woman_woman_girl_boy: ["family_women_girl_boy"],
		family_woman_woman_boy_boy: ["family_women_boys"],
		family_woman_woman_girl_girl: ["family_women_girls"],
		family_man_man_boy: ["family_men_boy"],
		family_man_man_girl: ["family_men_girl"],
		family_man_man_girl_boy: ["family_men_girl_boy"],
		family_man_man_boy_boy: ["family_men_boys"],
		family_man_man_girl_girl: ["family_men_girls"],
		cloud_with_lightning: ["cloud_lightning"],
		tornado: ["cloud_tornado", "cloud_with_tornado"],
		cloud_with_rain: ["cloud_rain"],
		cloud_with_snow: ["cloud_snow"],
		studio_microphone: ["microphone2"],
		honeybee: ["bee"],
		lion: ["lion_face"],
		satellite: ["artificial_satellite", "satellite_orbital"],
		computer_mouse: ["mouse_three_button", "three_button_mouse"],
		wind_face: ["wind_blowing_face"],
		man_golfing: ["golfer", "golfing_man"],
		building_construction: ["construction_site"],
		ice_hockey: ["hockey"],
		play_or_pause_button: ["play_pause"],
		film_projector: ["projector"],
		shopping: ["shopping_bags"],
		open_book: ["book"],
		national_park: ["park"],
		world_map: ["map"],
		pen: ["pen_ballpoint", "lower_left_ballpoint_pen"],
		e_mail: ["e-mail", "email"],
		atom_symbol: ["atom"],
		mantelpiece_clock: ["clock"],
		camera_flash: ["camera_with_flash"],
		film_strip: ["film_frames"],
		balance_scale: ["scales"],
		person_surfing: ["surfer"],
		man_surfing: ["surfing_man"],
		kiss_woman_man: ["couplekiss", "couplekiss_man_woman"],
		kiss_woman_woman: ["couplekiss_woman_woman", "female_couplekiss"],
		kiss_man_man: ["couplekiss_man_man", "male_couplekiss"],
		couple_with_heart_man_man: ["male_couple_with_heart"],
		couple_with_heart: ["couple_with_heart_woman_man"],
		couple_with_heart_woman_woman: ["female_couple_with_heart"],
		clamp: ["compression"],
		person_in_bed: ["sleeping_accommodation", "sleeping_bed"],
		om: ["om_symbol"],
		man_rowing_boat: [
			"rowing_boat",
			"rowboat",
			"rowing_man"
		],
		new_moon: ["moon"],
		fleur_de_lis: ["fleur-de-lis"],
		face_vomiting: ["puke"],
		smile: ["grinning_face_with_smiling_eyes"],
		frowning_with_open_mouth: ["frowning_face_with_open_mouth"],
		grinning_face: ["grinning"],
		smiley: ["grinning_face_with_big_eyes"],
		grinning_face_with_smiling_eyes: ["smile"],
		grin: ["beaming_face_with_smiling_eyes"],
		laughing: ["grinning_squinting_face", "satisfied"],
		sweat_smile: ["grinning_face_with_sweat"],
		rofl: ["rolling_on_the_floor_laughing"],
		joy: ["face_with_tears_of_joy"],
		wink: ["winking_face"],
		blush: ["smiling_face_with_smiling_eyes"],
		innocent: ["smiling_face_with_halo"],
		smiling_face_with_three_hearts: ["smiling_face_with_hearts"],
		heart_eyes: ["smiling_face_with_heart_eyes"],
		face_blowing_a_kiss: ["kissing_heart"],
		kissing_face: ["kissing"],
		kissing_face_with_closed_eyes: ["kissing_closed_eyes"],
		kissing_face_with_smiling_eyes: ["kissing_smiling_eyes"],
		face_savoring_food: ["yum"],
		face_with_tongue: ["stuck_out_tongue"],
		winking_face_with_tongue: ["stuck_out_tongue_winking_eye"],
		zany_face: ["crazy_face"],
		squinting_face_with_tongue: ["stuck_out_tongue_closed_eyes"],
		expressionless_face: ["expressionless"],
		face_without_mouth: ["no_mouth"],
		smirking_face: ["smirk"],
		unamused_face: ["unamused"],
		grimacing: ["grimacing_face"],
		relieved_face: ["relieved", "relaxed"],
		pensive_face: ["pensive"],
		sleepy_face: ["sleepy"],
		sleeping_face: ["sleeping"],
		face_with_medical_mask: ["mask"],
		face_with_crossed_out_eyes: ["dizzy_face"],
		confused: ["confused_face"],
		worried: ["worried_face"],
		open_mouth: ["face_with_open_mouth"],
		hushed_face: ["hushed"],
		astonished_face: ["astonished"],
		flushed_face: ["flushed"],
		frowning_face_with_open_mouth: ["frowning_with_open_mouth"],
		anguished_face: ["anguished"],
		fearful: ["fearful_face"],
		anxious_face_with_sweat: ["cold_sweat"],
		sad_but_relieved_face: ["disappointed_relieved"],
		cry: ["crying_face"],
		sob: ["loudly_crying_face"],
		scream: ["face_screaming_in_fear"],
		confounded_face: ["confounded"],
		persevering_face: ["persevere"],
		disappointed_face: ["disappointed"],
		downcast_face_with_sweat: ["sweat"],
		weary_face: ["weary"],
		face_with_steam_from_nose: ["triumph"],
		enraged_face: ["rage"],
		angry: ["angry_face"],
		face_with_symbols_on_mouth: ["face_with_symbols_over_mouth"],
		smiling_face_with_horns: ["smiling_imp"],
		angry_face_with_horns: ["imp"],
		ogre: ["japanese_ogre"],
		goblin: ["japanese_goblin"],
		alien_monster: ["space_invader"],
		grinning_cat: ["smiley_cat"],
		grinning_cat_with_smiling_eyes: ["smile_cat"],
		joy_cat: ["cat_with_tears_of_joy"],
		smiling_cat_with_heart_eyes: ["heart_eyes_cat"],
		cat_with_wry_smile: ["smirk_cat"],
		weary_cat: ["scream_cat"],
		crying_cat: ["crying_cat_face"],
		see_no_evil_monkey: ["see_no_evil"],
		hear_no_evil_monkey: ["hear_no_evil"],
		speak_no_evil_monkey: ["speak_no_evil"],
		heart_with_arrow: ["cupid"],
		heart_with_ribbon: ["gift_heart"],
		growing_heart: ["heartpulse"],
		beating_heart: ["heartbeat"],
		heart_exclamation: ["heavy_heart_exclamation", "heavy_heart_exclamation_mark_ornament"],
		heart: ["red_heart"],
		100: ["hundred_points"],
		anger_symbol: ["anger"],
		collision: ["boom"],
		sweat_droplets: ["sweat_drops"],
		dashing_away: ["dash"],
		waving_hand: ["wave"],
		victory_hand: ["v"],
		backhand_index_pointing_left: ["point_left"],
		backhand_index_pointing_right: ["point_right"],
		backhand_index_pointing_up: ["point_up_2"],
		backhand_index_pointing_down: ["point_down"],
		index_pointing_up: ["point_up"],
		"+1": ["thumbs_up", "thumbsup"],
		"-1": ["thumbs_down", "thumbsdown"],
		raised_fist: ["fist"],
		oncoming_fist: ["facepunch", "punch"],
		left_facing_fist: ["fist_left"],
		right_facing_fist: ["fist_right"],
		clap: ["clapping_hands"],
		raising_hands: ["raised_hands"],
		folded_hands: ["pray", "high_five"],
		nail_polish: ["nail_care"],
		flexed_biceps: ["muscle"],
		ear_with_hearing_aid: ["hear_with_hearing_aid"],
		mouth: ["lips"],
		person: ["adult"],
		person_blond_hair: ["person_with_blond_hair"],
		person_beard: ["bearded_person"],
		man_red_hair: ["man_red_haired"],
		man_curly_hair: ["man_curly_haired"],
		man_white_hair: ["man_white_haired"],
		woman_red_hair: ["woman_red_haired"],
		woman_curly_hair: ["woman_curly_haired"],
		woman_white_hair: ["woman_white_haired"],
		blonde_woman: ["woman_blond_hair"],
		blonde_man: ["man_blond_hair"],
		older_person: ["old_person", "older_adult"],
		man_frowning: ["frowning_man"],
		woman_frowning: ["frowning_woman"],
		man_pouting: ["pouting_man"],
		woman_pouting: ["pouting_woman"],
		person_pouting: ["person_with_pouting_face"],
		man_gesturing_no: ["no_good_man"],
		woman_gesturing_no: ["no_good_woman"],
		person_gesturing_no: ["no_good"],
		man_gesturing_ok: ["ok_man"],
		woman_gesturing_ok: ["ok_woman"],
		man_tipping_hand: ["tipping_hand_man"],
		woman_tipping_hand: ["tipping_hand_woman"],
		person_tipping_hand: ["information_desk_person"],
		man_raising_hand: ["raising_hand_man"],
		woman_raising_hand: ["raising_hand_woman"],
		person_raising_hand: ["raising_hand"],
		woman_bowing: ["bowing_woman"],
		woman_police_officer: ["policewoman"],
		woman_detective: ["female_detective"],
		guard: ["guardsman"],
		woman_guard: ["guardswoman"],
		person_with_skullcap: ["man_with_gua_pi_mao"],
		construction_worker_man: ["man_construction_worker"],
		construction_worker_woman: ["woman_construction_worker"],
		woman_wearing_turban: ["woman_with_turban"],
		man_wearing_turban: ["man_with_turban"],
		person_with_veil: ["bride_with_veil"],
		baby_angel: ["angel"],
		santa_claus: ["santa"],
		man_getting_massage: ["massage_man"],
		woman_getting_massage: ["massage_woman", "massage"],
		person_getting_haircut: ["haircut"],
		man_getting_haircut: ["haircut_man"],
		woman_getting_haircut: ["haircut_woman"],
		woman_walking: ["walking_woman"],
		man_with_white_cane: ["man_with_probing_cane"],
		woman_with_white_cane: ["woman_with_probing_cane"],
		woman_running: ["running_woman"],
		man_running: ["running_man", "runner"],
		woman_dancing: ["dancer"],
		people_with_bunny_ears: ["dancing_women", "dancers"],
		person_in_suit_levitating: [
			"business_suit_levitating",
			"man_in_business_suit_levitating",
			"levitate"
		],
		men_with_bunny_ears: ["dancing_men"],
		woman_golfing: ["golfing_woman"],
		woman_surfing: ["surfing_woman"],
		woman_rowing_boat: ["rowing_woman"],
		woman_swimming: ["swimming_woman"],
		man_swimming: ["swimming_man", "swimmer"],
		woman_bouncing_ball: ["basketball_woman"],
		woman_lifting_weights: ["weight_lifting_woman"],
		man_lifting_weights: ["weight_lifting_man"],
		man_biking: ["biking_man", "bicyclist"],
		woman_biking: ["biking_woman"],
		woman_mountain_biking: ["mountain_biking_woman"],
		man_mountain_biking: ["mountain_biking_man", "mountain_bicyclist"],
		person_taking_bath: ["bath"],
		women_holding_hands: ["two_women_holding_hands"],
		woman_and_man_holding_hands: ["couple"],
		men_holding_hands: ["two_men_holding_hands"],
		dog: ["dog2"],
		cat: ["cat2"],
		tiger: ["tiger2"],
		horse: ["racehorse"],
		cow: ["cow2"],
		pig: ["pig2"],
		fox: ["fox_face"],
		ewe: ["sheep"],
		camel: ["dromedary_camel"],
		mouse: ["mouse2"],
		rabbit: ["rabbit2"],
		panda: ["panda_face"],
		front_facing_baby_chick: ["hatched_chick"],
		spouting_whale: ["whale2"],
		spiral_shell: ["shell"],
		sheaf_of_rice: ["ear_of_rice"],
		leaf_fluttering_in_wind: ["leaves"],
		red_apple: ["apple"],
		ear_of_corn: ["corn"],
		cheese_wedge: ["cheese"],
		french_fries: ["fries"],
		hot_dog: ["hotdog"],
		cooking: ["fried_egg"],
		pot_of_food: ["stew"],
		bento_box: ["bento"],
		cooked_rice: ["rice"],
		curry_rice: ["curry"],
		steaming_bowl: ["ramen"],
		roasted_sweet_potato: ["sweet_potato"],
		fish_cake_with_swirl: ["fish_cake"],
		soft_ice_cream: ["icecream"],
		birthday_cake: ["birthday"],
		shortcake: ["cake"],
		glass_of_milk: ["milk_glass"],
		hot_beverage: ["coffee"],
		teacup_without_handle: ["tea"],
		bottle_with_popping_cork: ["champagne"],
		cocktail_glass: ["cocktail"],
		beer_mug: ["beer"],
		clinking_beer_mugs: ["beers"],
		mate: ["maté"],
		ice: ["ice_cube"],
		shushing_face: ["sushing_face"],
		fork_and_knife_with_plate: ["fork_knife_plate", "plate_with_cutlery"],
		kitchen_knife: ["hocho", "knife"],
		globe_showing_europe_africa: ["earth_africa"],
		globe_showing_americas: ["earth_americas"],
		globe_showing_asia_australia: ["earth_asia"],
		snow_capped_mountain: ["mountain_snow"],
		beach_with_umbrella: [
			"beach_umbrella",
			"parasol_on_ground",
			"beach"
		],
		office_building: ["office"],
		post_office: ["european_post_office"],
		castle: ["european_castle"],
		sunset: ["city_sunrise"],
		hot_springs: ["hotsprings"],
		barber_pole: ["barber"],
		locomotive: ["steam_locomotive"],
		high_speed_train: ["bullettrain_side"],
		bullet_train: ["bullettrain_front"],
		train: ["train2"],
		automobile: ["red_car", "car"],
		sport_utility_vehicle: ["blue_car"],
		delivery_truck: ["truck"],
		bicycle: ["bike"],
		bus_stop: ["busstop"],
		fuel_pump: ["fuelpump"],
		police_car_light: ["rotating_light"],
		horizontal_traffic_light: ["traffic_light"],
		airplane_departure: ["flight_departure"],
		airplane_arrival: ["flight_arrival", "airplane_arriving"],
		hourglass_done: ["hourglass"],
		hourglass_not_done: ["hourglass_flowing_sand"],
		twelve_o_clock: ["clock12"],
		twelve_thirty: ["clock1230"],
		one_o_clock: ["clock1"],
		one_thirty: ["clock130"],
		two_o_clock: ["clock2"],
		two_thirty: ["clock230"],
		three_o_clock: ["clock3"],
		three_thirty: ["clock330"],
		four_o_clock: ["clock4"],
		four_thirty: ["clock430"],
		five_o_clock: ["clock5"],
		five_thirty: ["clock530"],
		six_o_clock: ["clock6"],
		six_thirty: ["clock630"],
		seven_o_clock: ["clock7"],
		seven_thirty: ["clock730"],
		eight_o_clock: ["clock8"],
		eight_thirty: ["clock830"],
		nine_o_clock: ["clock9"],
		nine_thirty: ["clock930"],
		ten_o_clock: ["clock10"],
		ten_thirty: ["clock1030"],
		eleven_o_clock: ["clock11"],
		eleven_thirty: ["clock1130"],
		new_moon_face: ["new_moon_with_face"],
		first_quarter_moon_face: ["first_quarter_moon_with_face"],
		last_quarter_moon_face: ["last_quarter_moon_with_face"],
		sun: ["sunny"],
		full_moon_face: ["full_moon_with_face"],
		ringed_planet: ["ringer_planet"],
		glowing_star: ["star2"],
		shooting_star: ["stars"],
		high_voltage: ["zap"],
		snowman: ["snowman_with_snow"],
		snowman_without_snow: ["snowman2"],
		ocean: ["water_wave"],
		tada: ["party_popper"],
		pine_decoration: ["bamboo"],
		japanese_dolls: ["dolls"],
		carp_streamer: ["flags"],
		moon_viewing_ceremony: ["rice_scene"],
		red_envelope: ["red_gift_envelope"],
		wrapped_gift: ["gift"],
		admission_tickets: ["tickets"],
		soccer_ball: ["soccer"],
		american_football: ["football"],
		in_hole: ["golf"],
		fishing_pole: ["fishing_pole_and_fish"],
		running_shirt: ["running_shirt_with_sash"],
		skis: ["ski"],
		bullseye: ["dart"],
		yoyo: ["yo_yo", "yo-yo"],
		water_pistol: ["gun"],
		pool_8_ball: ["8ball"],
		puzzle_piece: ["jigsaw"],
		spade_suit: ["spades"],
		heart_suit: ["hearts"],
		diamond_suit: ["diamonds"],
		club_suit: ["clubs"],
		joker: ["black_joker"],
		mahjong_red_dragon: ["mahjong"],
		artist_palette: ["art"],
		glasses: ["eyeglasses"],
		sunglasses: ["dark_sunglasses"],
		t_shirt: ["tshirt", "shirt"],
		woman_s_clothes: ["womans_clothes"],
		clutch_bag: ["pouch"],
		shopping_bags: ["shopping"],
		backpack: ["school_satchel"],
		man_s_shoe: ["mans_shoe"],
		running_shoe: ["athletic_shoe"],
		high_heeled_shoe: ["high_heel"],
		woman_s_sandal: ["sandal"],
		woman_s_boot: ["boot"],
		woman_s_hat: ["womans_hat"],
		top_hat: ["tophat"],
		graduation_cap: ["mortar_board"],
		rescue_worker_s_helmet: [
			"rescue_worker_helmet",
			"helmet_with_cross",
			"helmet_with_white_cross"
		],
		gem_stone: ["gem"],
		muted_speaker: ["mute"],
		speaker_low_volume: ["speaker"],
		speaker_medium_volume: ["sound"],
		speaker_high_volume: ["loud_sound"],
		megaphone: ["mega"],
		bell_with_slash: ["no_bell"],
		musical_notes: ["notes"],
		headphone: ["headphones"],
		mobile_phone: ["iphone"],
		mobile_phone_with_arrow: ["calling"],
		telephone: ["phone"],
		fax_machine: ["fax"],
		laptop: ["computer"],
		computer_disk: ["minidisc"],
		optical_disk: ["cd"],
		film_frames: ["film_strip"],
		clapper_board: ["clapper"],
		television: ["tv"],
		camera_with_flash: ["camera_flash"],
		videocassette: ["vhs"],
		magnifying_glass_tilted_left: ["mag"],
		magnifying_glass_tilted_right: ["mag_right"],
		light_bulb: ["bulb"],
		red_paper_lantern: ["izakaya_lantern"],
		rolled_up_newspaper: ["newspaper_roll", "newspaper2"],
		money_bag: ["moneybag"],
		yen_banknote: ["yen"],
		dollar_banknote: ["dollar"],
		euro_banknote: ["euro"],
		pound_banknote: ["pound"],
		chart_increasing_with_yen: ["chart"],
		closed_mailbox_with_raised_flag: ["mailbox"],
		closed_mailbox_with_lowered_flag: ["mailbox_closed"],
		open_mailbox_with_raised_flag: ["mailbox_with_mail"],
		open_mailbox_with_lowered_flag: ["mailbox_with_no_mail"],
		ballot_box_with_ballot: ["ballot_box"],
		pencil: ["pencil2"],
		date: ["calendar"],
		chart_increasing: ["chart_with_upwards_trend"],
		chart_decreasing: ["chart_with_downwards_trend"],
		linked_paperclips: ["paperclips"],
		locked: ["lock"],
		unlocked: ["unlock"],
		locked_with_pen: ["lock_with_ink_pen"],
		locked_with_key: ["closed_lock_with_key"],
		white_cane: ["probing_cane"],
		roll_of_paper: ["roll_of_toilet_paper"],
		cigarette: ["smoking"],
		moai: ["moyai"],
		atm_sign: ["atm"],
		litter_in_bin_sign: ["put_litter_in_its_place"],
		wheelchair_symbol: ["wheelchair"],
		men_s_room: ["mens"],
		women_s_room: ["womens"],
		water_closet: ["wc"],
		prohibited: ["no_entry_sign"],
		no_littering: ["do_not_litter"],
		non_potable_water: ["non-potable_water"],
		no_one_under_eighteen: ["underage"],
		up_arrow: ["arrow_up"],
		up_right_arrow: ["arrow_upper_right"],
		right_arrow: ["arrow_right"],
		down_right_arrow: ["arrow_lower_right"],
		down_arrow: ["arrow_down"],
		down_left_arrow: ["arrow_lower_left"],
		left_arrow: ["arrow_left"],
		up_left_arrow: ["arrow_upper_left"],
		up_down_arrow: ["arrow_up_down"],
		right_arrow_curving_left: ["leftwards_arrow_with_hook"],
		left_arrow_curving_right: ["arrow_right_hook"],
		right_arrow_curving_up: ["arrow_heading_up"],
		right_arrow_curving_down: ["arrow_heading_down"],
		clockwise_vertical_arrows: ["arrows_clockwise"],
		counterclockwise_arrows_button: ["arrows_counterclockwise"],
		back_arrow: ["back"],
		end_arrow: ["end"],
		on_arrow: ["on"],
		soon_arrow: ["soon"],
		top_arrow: ["top"],
		dotted_six_pointed_star: ["six_pointed_star"],
		scorpio: ["scorpius"],
		shuffle_tracks_button: ["twisted_rightwards_arrows"],
		repeat_button: ["repeat"],
		repeat_single_button: ["repeat_one"],
		play_button: ["arrow_forward"],
		fast_forward_button: ["fast_forward"],
		reverse_button: ["arrow_backward"],
		fast_reverse_button: ["rewind"],
		last_track_button: [
			"previous_track_button",
			"track_previous",
			"previous_track"
		],
		upwards_button: ["arrow_up_small"],
		fast_up_button: ["arrow_double_up"],
		downwards_button: ["arrow_down_small"],
		fast_down_button: ["arrow_double_down"],
		dim_button: ["low_brightness"],
		bright_button: ["high_brightness"],
		antenna_bars: ["signal_strength"],
		multiply: ["heavy_multiplication_x"],
		plus: ["heavy_plus_sign"],
		minus: ["heavy_minus_sign"],
		divide: ["heavy_division_sign"],
		double_exclamation_mark: ["bangbang"],
		exclamation_question_mark: ["interrobang"],
		red_question_mark: ["question"],
		white_question_mark: ["grey_question"],
		white_exclamation_mark: ["grey_exclamation"],
		red_exclamation_mark: ["exclamation"],
		recycling_symbol: ["recycle"],
		trident_emblem: ["trident"],
		japanese_symbol_for_beginner: ["beginner"],
		hollow_red_circle: ["o"],
		white_check_mark: ["check_mark_button"],
		check_box_with_check: ["ballot_box_with_check"],
		check_mark: ["heavy_check_mark"],
		cross_mark: ["x"],
		cross_mark_button: ["negative_squared_cross_mark"],
		double_curly_loop: ["loop"],
		eight_pointed_star: ["eight_pointed_black_star"],
		trade_mark: ["tm"],
		hash: ["keycap_hash", "keycap_#"],
		asterisk: [
			"keycap_asterisk",
			"keycap_*",
			"keycap_star"
		],
		zero: ["keycap_0"],
		one: ["keycap_1"],
		two: ["keycap_2"],
		three: ["keycap_3"],
		four: ["keycap_4"],
		five: ["keycap_5"],
		six: ["keycap_6"],
		seven: ["keycap_7"],
		eight: ["keycap_8"],
		nine: ["keycap_9"],
		ten: ["keycap_10", "keycap_ten"],
		input_latin_uppercase: ["capital_abcd"],
		input_latin_lowercase: ["abcd"],
		1234: ["input_numbers"],
		input_symbols: ["symbols"],
		input_latin_letters: ["abc"],
		a_button_blood_type: ["a"],
		ab_button_blood_type: ["ab"],
		b_button_blood_type: ["b"],
		cl_button: ["cl"],
		cool_button: ["cool"],
		free_button: ["free"],
		information_source: ["information"],
		id_button: ["id"],
		circled_m: ["m"],
		new_button: ["new"],
		ng_button: ["ng"],
		o_button_blood_type: ["o2"],
		ok_button: ["ok"],
		p_button: ["parking"],
		sos_button: ["sos"],
		up_button: ["up"],
		vs_button: ["vs"],
		japanese_vacancy_button: ["u7a7a"],
		japanese_discount_button: ["u5272"],
		japanese_here_button: ["koko"],
		japanese_not_free_of_charge_button: ["sa", "u6709"],
		japanese_application_button: ["u7533"],
		japanese_bargain_button: ["ideograph_advantage"],
		japanese_prohibited_button: ["u7981"],
		japanese_acceptable_button: ["accept"],
		japanese_congratulations_button: ["congratulations"],
		japanese_secret_button: ["secret"],
		japanese_open_for_business_button: ["u55b6"],
		japanese_monthly_amount_button: ["u6708"],
		japanese_passing_grade_button: ["u5408"],
		japanese_no_vacancy_button: ["u6e80"],
		japanese_free_of_charge_button: ["u7121"],
		japanese_reserved_button: ["u6307"],
		blue_circle: ["large_blue_circle"],
		red_triangle_pointed_up: ["small_red_triangle"],
		red_triangle_pointed_down: ["small_red_triangle_down"],
		diamond_with_a_dot: ["diamond_shape_with_a_dot_inside"],
		chequered_flag: ["checkered_flag"],
		triangular_flag: ["triangular_flag_on_post"],
		åland_islands: ["aland_islands"],
		piñata: ["pinata"],
		cocos_keeling_islands: ["cocos_islands"],
		côte_d_ivoire: ["cote_divoire", "cote_d_ivoire"],
		china: ["cn", "flag_cn"],
		curaçao: ["curacao"],
		czechia: ["czech_republic"],
		türkiye: [
			"turkiye",
			"tr",
			"flag_tr"
		],
		germany: ["de", "flag_de"],
		ceuta_melilla: ["ceuta_and_melilla"],
		spain: ["es", "flag_es"],
		european_union: ["eu"],
		france: ["fr", "flag_fr"],
		hong_kong_sar_china: ["hong_kong"],
		heard_mcdonald_islands: ["heard_and_mc_donald_islands"],
		italy: ["it", "flag_it"],
		japan: ["jp", "flag_jp"],
		south_korea: ["kr", "flag_kr"],
		north_macedonia: ["macedonia"],
		myanmar_burma: ["myanmar"],
		macao_sar_china: ["macau"],
		russia: ["ru", "flag_ru"],
		svalbard_jan_mayen: ["svalbard_and_jan_mayen"],
		eswatini: ["swaziland"],
		united_states: ["us", "flag_us"],
		united_kingdom: [
			"uk",
			"gb",
			"flag_gb"
		]
	};
	const translations = {
		":)": "slight_smile",
		":-)": "slight_smile",
		"^_^": "slight_smile",
		"^__^": "slight_smile",
		":(": "frowning",
		":-(": "frowning",
		";)": "wink",
		";-)": "wink",
		":'(": "cry",
		":'-(": "cry",
		":-'(": "cry",
		":p": "stuck_out_tongue",
		":P": "stuck_out_tongue",
		":-P": "stuck_out_tongue",
		":O": "open_mouth",
		":-O": "open_mouth",
		":D": "smiley",
		":-D": "smiley",
		":|": "expressionless",
		":-|": "expressionless",
		":/": "confused",
		"8-)": "sunglasses",
		";P": "stuck_out_tongue_winking_eye",
		";-P": "stuck_out_tongue_winking_eye",
		":$": "blush",
		":-$": "blush"
	};
	const replacements = {
		"😀": "grinning_face",
		"😃": "smiley",
		"😄": "grinning_face_with_smiling_eyes",
		"😁": "grin",
		"😆": "laughing",
		"😅": "sweat_smile",
		"🤣": "rofl",
		"😂": "joy",
		"🙂": "slightly_smiling_face",
		"🙃": "upside_down_face",
		"🫠": "melting_face",
		"😉": "wink",
		"😊": "blush",
		"😇": "innocent",
		"🥰": "smiling_face_with_three_hearts",
		"😍": "heart_eyes",
		"🤩": "star_struck",
		"😘": "face_blowing_a_kiss",
		"😗": "kissing_face",
		"☺": "smiling_face",
		"😚": "kissing_face_with_closed_eyes",
		"😙": "kissing_face_with_smiling_eyes",
		"🥲": "smiling_face_with_tear",
		"😋": "face_savoring_food",
		"😛": "face_with_tongue",
		"😜": "winking_face_with_tongue",
		"🤪": "zany_face",
		"😝": "squinting_face_with_tongue",
		"🤑": "money_mouth_face",
		"🤗": "hugs",
		"🤭": "face_with_hand_over_mouth",
		"🫢": "face_with_open_eyes_and_hand_over_mouth",
		"🫣": "face_with_peeking_eye",
		"🤫": "shushing_face",
		"🤔": "thinking",
		"🫡": "saluting_face",
		"🤐": "zipper_mouth_face",
		"🤨": "face_with_raised_eyebrow",
		"😐": "neutral_face",
		"😑": "expressionless_face",
		"😶": "face_without_mouth",
		"🫥": "dotted_line_face",
		"😶‍🌫️": "face_in_clouds",
		"😏": "smirking_face",
		"😒": "unamused_face",
		"🙄": "roll_eyes",
		"😬": "grimacing",
		"😮‍💨": "face_exhaling",
		"🤥": "lying_face",
		"🫨": "shaking_face",
		"🙂‍↔️": "head_shaking_horizontally",
		"🙂‍↕️": "head_shaking_vertically",
		"😌": "relieved_face",
		"😔": "pensive_face",
		"😪": "sleepy_face",
		"🤤": "drooling_face",
		"😴": "sleeping_face",
		"🫩": "face_with_bags_under_eyes",
		"😷": "face_with_medical_mask",
		"🤒": "face_with_thermometer",
		"🤕": "face_with_head_bandage",
		"🤢": "nauseated_face",
		"🤮": "face_vomiting",
		"🤧": "sneezing_face",
		"🥵": "hot_face",
		"🥶": "cold_face",
		"🥴": "woozy_face",
		"😵": "face_with_crossed_out_eyes",
		"😵‍💫": "face_with_spiral_eyes",
		"🤯": "exploding_head",
		"🤠": "cowboy_hat_face",
		"🥳": "partying_face",
		"🥸": "disguised_face",
		"😎": "smiling_face_with_sunglasses",
		"🤓": "nerd_face",
		"🧐": "face_with_monocle",
		"😕": "confused",
		"🫤": "face_with_diagonal_mouth",
		"😟": "worried",
		"🙁": "slightly_frowning_face",
		"☹": "frowning",
		"😮": "open_mouth",
		"😯": "hushed_face",
		"😲": "astonished_face",
		"😳": "flushed_face",
		"🫪": "distorted_face",
		"🥺": "pleading_face",
		"🥹": "face_holding_back_tears",
		"😦": "frowning_face_with_open_mouth",
		"😧": "anguished_face",
		"😨": "fearful",
		"😰": "anxious_face_with_sweat",
		"😥": "sad_but_relieved_face",
		"😢": "cry",
		"😭": "sob",
		"😱": "scream",
		"😖": "confounded_face",
		"😣": "persevering_face",
		"😞": "disappointed_face",
		"😓": "downcast_face_with_sweat",
		"😩": "weary_face",
		"😫": "tired_face",
		"🥱": "yawning_face",
		"😤": "face_with_steam_from_nose",
		"😡": "enraged_face",
		"😠": "angry",
		"🤬": "face_with_symbols_on_mouth",
		"😈": "smiling_face_with_horns",
		"👿": "angry_face_with_horns",
		"💀": "skull",
		"☠": "skull_and_crossbones",
		"💩": "poop",
		"🤡": "clown_face",
		"👹": "ogre",
		"👺": "goblin",
		"👻": "ghost",
		"👽": "alien",
		"👾": "alien_monster",
		"🤖": "robot",
		"😺": "grinning_cat",
		"😸": "grinning_cat_with_smiling_eyes",
		"😹": "joy_cat",
		"😻": "smiling_cat_with_heart_eyes",
		"😼": "cat_with_wry_smile",
		"😽": "kissing_cat",
		"🙀": "weary_cat",
		"😿": "crying_cat",
		"😾": "pouting_cat",
		"🙈": "see_no_evil_monkey",
		"🙉": "hear_no_evil_monkey",
		"🙊": "speak_no_evil_monkey",
		"💌": "love_letter",
		"💘": "heart_with_arrow",
		"💝": "heart_with_ribbon",
		"💖": "sparkling_heart",
		"💗": "growing_heart",
		"💓": "beating_heart",
		"💞": "revolving_hearts",
		"💕": "two_hearts",
		"💟": "heart_decoration",
		"❣": "heart_exclamation",
		"💔": "broken_heart",
		"❤️‍🔥": "heart_on_fire",
		"❤️‍🩹": "mending_heart",
		"❤": "heart",
		"🩷": "pink_heart",
		"🧡": "orange_heart",
		"💛": "yellow_heart",
		"💚": "green_heart",
		"💙": "blue_heart",
		"🩵": "light_blue_heart",
		"💜": "purple_heart",
		"🤎": "brown_heart",
		"🖤": "black_heart",
		"🩶": "grey_heart",
		"🤍": "white_heart",
		"💋": "kiss_mark",
		"💯": "100",
		"💢": "anger_symbol",
		"🫯": "fight_cloud",
		"💥": "collision",
		"💫": "dizzy",
		"💦": "sweat_droplets",
		"💨": "dashing_away",
		"🕳": "hole",
		"💬": "speech_balloon",
		"👁️‍🗨️": "eye_in_speech_bubble",
		"🗨": "left_speech_bubble",
		"🗯": "right_anger_bubble",
		"💭": "thought_balloon",
		"💤": "zzz",
		"👋": "waving_hand",
		"👋🏻": "waving_hand:t2",
		"👋🏼": "waving_hand:t3",
		"👋🏽": "waving_hand:t4",
		"👋🏾": "waving_hand:t5",
		"👋🏿": "waving_hand:t6",
		"🤚": "raised_back_of_hand",
		"🤚🏻": "raised_back_of_hand:t2",
		"🤚🏼": "raised_back_of_hand:t3",
		"🤚🏽": "raised_back_of_hand:t4",
		"🤚🏾": "raised_back_of_hand:t5",
		"🤚🏿": "raised_back_of_hand:t6",
		"🖐": "hand_with_fingers_splayed",
		"🖐🏻": "hand_with_fingers_splayed:t2",
		"🖐🏼": "hand_with_fingers_splayed:t3",
		"🖐🏽": "hand_with_fingers_splayed:t4",
		"🖐🏾": "hand_with_fingers_splayed:t5",
		"🖐🏿": "hand_with_fingers_splayed:t6",
		"✋": "raised_hand",
		"✋🏻": "raised_hand:t2",
		"✋🏼": "raised_hand:t3",
		"✋🏽": "raised_hand:t4",
		"✋🏾": "raised_hand:t5",
		"✋🏿": "raised_hand:t6",
		"🖖": "vulcan_salute",
		"🖖🏻": "vulcan_salute:t2",
		"🖖🏼": "vulcan_salute:t3",
		"🖖🏽": "vulcan_salute:t4",
		"🖖🏾": "vulcan_salute:t5",
		"🖖🏿": "vulcan_salute:t6",
		"🫱": "rightwards_hand",
		"🫱🏻": "rightwards_hand:t2",
		"🫱🏼": "rightwards_hand:t3",
		"🫱🏽": "rightwards_hand:t4",
		"🫱🏾": "rightwards_hand:t5",
		"🫱🏿": "rightwards_hand:t6",
		"🫲": "leftwards_hand",
		"🫲🏻": "leftwards_hand:t2",
		"🫲🏼": "leftwards_hand:t3",
		"🫲🏽": "leftwards_hand:t4",
		"🫲🏾": "leftwards_hand:t5",
		"🫲🏿": "leftwards_hand:t6",
		"🫳": "palm_down_hand",
		"🫳🏻": "palm_down_hand:t2",
		"🫳🏼": "palm_down_hand:t3",
		"🫳🏽": "palm_down_hand:t4",
		"🫳🏾": "palm_down_hand:t5",
		"🫳🏿": "palm_down_hand:t6",
		"🫴": "palm_up_hand",
		"🫴🏻": "palm_up_hand:t2",
		"🫴🏼": "palm_up_hand:t3",
		"🫴🏽": "palm_up_hand:t4",
		"🫴🏾": "palm_up_hand:t5",
		"🫴🏿": "palm_up_hand:t6",
		"🫷": "leftwards_pushing_hand",
		"🫷🏻": "leftwards_pushing_hand:t2",
		"🫷🏼": "leftwards_pushing_hand:t3",
		"🫷🏽": "leftwards_pushing_hand:t4",
		"🫷🏾": "leftwards_pushing_hand:t5",
		"🫷🏿": "leftwards_pushing_hand:t6",
		"🫸": "rightwards_pushing_hand",
		"🫸🏻": "rightwards_pushing_hand:t2",
		"🫸🏼": "rightwards_pushing_hand:t3",
		"🫸🏽": "rightwards_pushing_hand:t4",
		"🫸🏾": "rightwards_pushing_hand:t5",
		"🫸🏿": "rightwards_pushing_hand:t6",
		"👌": "ok_hand",
		"👌🏻": "ok_hand:t2",
		"👌🏼": "ok_hand:t3",
		"👌🏽": "ok_hand:t4",
		"👌🏾": "ok_hand:t5",
		"👌🏿": "ok_hand:t6",
		"🤌": "pinched_fingers",
		"🤌🏻": "pinched_fingers:t2",
		"🤌🏼": "pinched_fingers:t3",
		"🤌🏽": "pinched_fingers:t4",
		"🤌🏾": "pinched_fingers:t5",
		"🤌🏿": "pinched_fingers:t6",
		"🤏": "pinching_hand",
		"🤏🏻": "pinching_hand:t2",
		"🤏🏼": "pinching_hand:t3",
		"🤏🏽": "pinching_hand:t4",
		"🤏🏾": "pinching_hand:t5",
		"🤏🏿": "pinching_hand:t6",
		"✌": "victory_hand",
		"✌🏻": "victory_hand:t2",
		"✌🏼": "victory_hand:t3",
		"✌🏽": "victory_hand:t4",
		"✌🏾": "victory_hand:t5",
		"✌🏿": "victory_hand:t6",
		"🤞": "crossed_fingers",
		"🤞🏻": "crossed_fingers:t2",
		"🤞🏼": "crossed_fingers:t3",
		"🤞🏽": "crossed_fingers:t4",
		"🤞🏾": "crossed_fingers:t5",
		"🤞🏿": "crossed_fingers:t6",
		"🫰": "hand_with_index_finger_and_thumb_crossed",
		"🫰🏻": "hand_with_index_finger_and_thumb_crossed:t2",
		"🫰🏼": "hand_with_index_finger_and_thumb_crossed:t3",
		"🫰🏽": "hand_with_index_finger_and_thumb_crossed:t4",
		"🫰🏾": "hand_with_index_finger_and_thumb_crossed:t5",
		"🫰🏿": "hand_with_index_finger_and_thumb_crossed:t6",
		"🤟": "love_you_gesture",
		"🤟🏻": "love_you_gesture:t2",
		"🤟🏼": "love_you_gesture:t3",
		"🤟🏽": "love_you_gesture:t4",
		"🤟🏾": "love_you_gesture:t5",
		"🤟🏿": "love_you_gesture:t6",
		"🤘": "sign_of_the_horns",
		"🤘🏻": "sign_of_the_horns:t2",
		"🤘🏼": "sign_of_the_horns:t3",
		"🤘🏽": "sign_of_the_horns:t4",
		"🤘🏾": "sign_of_the_horns:t5",
		"🤘🏿": "sign_of_the_horns:t6",
		"🤙": "call_me_hand",
		"🤙🏻": "call_me_hand:t2",
		"🤙🏼": "call_me_hand:t3",
		"🤙🏽": "call_me_hand:t4",
		"🤙🏾": "call_me_hand:t5",
		"🤙🏿": "call_me_hand:t6",
		"👈": "backhand_index_pointing_left",
		"👈🏻": "backhand_index_pointing_left:t2",
		"👈🏼": "backhand_index_pointing_left:t3",
		"👈🏽": "backhand_index_pointing_left:t4",
		"👈🏾": "backhand_index_pointing_left:t5",
		"👈🏿": "backhand_index_pointing_left:t6",
		"👉": "backhand_index_pointing_right",
		"👉🏻": "backhand_index_pointing_right:t2",
		"👉🏼": "backhand_index_pointing_right:t3",
		"👉🏽": "backhand_index_pointing_right:t4",
		"👉🏾": "backhand_index_pointing_right:t5",
		"👉🏿": "backhand_index_pointing_right:t6",
		"👆": "backhand_index_pointing_up",
		"👆🏻": "backhand_index_pointing_up:t2",
		"👆🏼": "backhand_index_pointing_up:t3",
		"👆🏽": "backhand_index_pointing_up:t4",
		"👆🏾": "backhand_index_pointing_up:t5",
		"👆🏿": "backhand_index_pointing_up:t6",
		"🖕": "fu",
		"🖕🏻": "fu:t2",
		"🖕🏼": "fu:t3",
		"🖕🏽": "fu:t4",
		"🖕🏾": "fu:t5",
		"🖕🏿": "fu:t6",
		"👇": "backhand_index_pointing_down",
		"👇🏻": "backhand_index_pointing_down:t2",
		"👇🏼": "backhand_index_pointing_down:t3",
		"👇🏽": "backhand_index_pointing_down:t4",
		"👇🏾": "backhand_index_pointing_down:t5",
		"👇🏿": "backhand_index_pointing_down:t6",
		"☝": "index_pointing_up",
		"☝🏻": "index_pointing_up:t2",
		"☝🏼": "index_pointing_up:t3",
		"☝🏽": "index_pointing_up:t4",
		"☝🏾": "index_pointing_up:t5",
		"☝🏿": "index_pointing_up:t6",
		"🫵": "index_pointing_at_the_viewer",
		"🫵🏻": "index_pointing_at_the_viewer:t2",
		"🫵🏼": "index_pointing_at_the_viewer:t3",
		"🫵🏽": "index_pointing_at_the_viewer:t4",
		"🫵🏾": "index_pointing_at_the_viewer:t5",
		"🫵🏿": "index_pointing_at_the_viewer:t6",
		"👍": "+1",
		"👍🏻": "+1:t2",
		"👍🏼": "+1:t3",
		"👍🏽": "+1:t4",
		"👍🏾": "+1:t5",
		"👍🏿": "+1:t6",
		"👎": "-1",
		"👎🏻": "-1:t2",
		"👎🏼": "-1:t3",
		"👎🏽": "-1:t4",
		"👎🏾": "-1:t5",
		"👎🏿": "-1:t6",
		"✊": "raised_fist",
		"✊🏻": "raised_fist:t2",
		"✊🏼": "raised_fist:t3",
		"✊🏽": "raised_fist:t4",
		"✊🏾": "raised_fist:t5",
		"✊🏿": "raised_fist:t6",
		"👊": "oncoming_fist",
		"👊🏻": "oncoming_fist:t2",
		"👊🏼": "oncoming_fist:t3",
		"👊🏽": "oncoming_fist:t4",
		"👊🏾": "oncoming_fist:t5",
		"👊🏿": "oncoming_fist:t6",
		"🤛": "left_facing_fist",
		"🤛🏻": "left_facing_fist:t2",
		"🤛🏼": "left_facing_fist:t3",
		"🤛🏽": "left_facing_fist:t4",
		"🤛🏾": "left_facing_fist:t5",
		"🤛🏿": "left_facing_fist:t6",
		"🤜": "right_facing_fist",
		"🤜🏻": "right_facing_fist:t2",
		"🤜🏼": "right_facing_fist:t3",
		"🤜🏽": "right_facing_fist:t4",
		"🤜🏾": "right_facing_fist:t5",
		"🤜🏿": "right_facing_fist:t6",
		"👏": "clap",
		"👏🏻": "clap:t2",
		"👏🏼": "clap:t3",
		"👏🏽": "clap:t4",
		"👏🏾": "clap:t5",
		"👏🏿": "clap:t6",
		"🙌": "raising_hands",
		"🙌🏻": "raising_hands:t2",
		"🙌🏼": "raising_hands:t3",
		"🙌🏽": "raising_hands:t4",
		"🙌🏾": "raising_hands:t5",
		"🙌🏿": "raising_hands:t6",
		"🫶": "heart_hands",
		"🫶🏻": "heart_hands:t2",
		"🫶🏼": "heart_hands:t3",
		"🫶🏽": "heart_hands:t4",
		"🫶🏾": "heart_hands:t5",
		"🫶🏿": "heart_hands:t6",
		"👐": "open_hands",
		"👐🏻": "open_hands:t2",
		"👐🏼": "open_hands:t3",
		"👐🏽": "open_hands:t4",
		"👐🏾": "open_hands:t5",
		"👐🏿": "open_hands:t6",
		"🤲": "palms_up_together",
		"🤲🏻": "palms_up_together:t2",
		"🤲🏼": "palms_up_together:t3",
		"🤲🏽": "palms_up_together:t4",
		"🤲🏾": "palms_up_together:t5",
		"🤲🏿": "palms_up_together:t6",
		"🤝": "handshake",
		"🤝🏻": "handshake:t2",
		"🤝🏼": "handshake:t3",
		"🤝🏽": "handshake:t4",
		"🤝🏾": "handshake:t5",
		"🤝🏿": "handshake:t6",
		"🙏": "folded_hands",
		"🙏🏻": "folded_hands:t2",
		"🙏🏼": "folded_hands:t3",
		"🙏🏽": "folded_hands:t4",
		"🙏🏾": "folded_hands:t5",
		"🙏🏿": "folded_hands:t6",
		"✍": "writing_hand",
		"✍🏻": "writing_hand:t2",
		"✍🏼": "writing_hand:t3",
		"✍🏽": "writing_hand:t4",
		"✍🏾": "writing_hand:t5",
		"✍🏿": "writing_hand:t6",
		"💅": "nail_polish",
		"💅🏻": "nail_polish:t2",
		"💅🏼": "nail_polish:t3",
		"💅🏽": "nail_polish:t4",
		"💅🏾": "nail_polish:t5",
		"💅🏿": "nail_polish:t6",
		"🤳": "selfie",
		"🤳🏻": "selfie:t2",
		"🤳🏼": "selfie:t3",
		"🤳🏽": "selfie:t4",
		"🤳🏾": "selfie:t5",
		"🤳🏿": "selfie:t6",
		"💪": "flexed_biceps",
		"💪🏻": "flexed_biceps:t2",
		"💪🏼": "flexed_biceps:t3",
		"💪🏽": "flexed_biceps:t4",
		"💪🏾": "flexed_biceps:t5",
		"💪🏿": "flexed_biceps:t6",
		"🦾": "mechanical_arm",
		"🦿": "mechanical_leg",
		"🦵": "leg",
		"🦵🏻": "leg:t2",
		"🦵🏼": "leg:t3",
		"🦵🏽": "leg:t4",
		"🦵🏾": "leg:t5",
		"🦵🏿": "leg:t6",
		"🦶": "foot",
		"🦶🏻": "foot:t2",
		"🦶🏼": "foot:t3",
		"🦶🏽": "foot:t4",
		"🦶🏾": "foot:t5",
		"🦶🏿": "foot:t6",
		"👂": "ear",
		"👂🏻": "ear:t2",
		"👂🏼": "ear:t3",
		"👂🏽": "ear:t4",
		"👂🏾": "ear:t5",
		"👂🏿": "ear:t6",
		"🦻": "ear_with_hearing_aid",
		"🦻🏻": "ear_with_hearing_aid:t2",
		"🦻🏼": "ear_with_hearing_aid:t3",
		"🦻🏽": "ear_with_hearing_aid:t4",
		"🦻🏾": "ear_with_hearing_aid:t5",
		"🦻🏿": "ear_with_hearing_aid:t6",
		"👃": "nose",
		"👃🏻": "nose:t2",
		"👃🏼": "nose:t3",
		"👃🏽": "nose:t4",
		"👃🏾": "nose:t5",
		"👃🏿": "nose:t6",
		"🧠": "brain",
		"🫀": "anatomical_heart",
		"🫁": "lungs",
		"🦷": "tooth",
		"🦴": "bone",
		"👀": "eyes",
		"👁": "eye",
		"👅": "tongue",
		"👄": "mouth",
		"🫦": "biting_lip",
		"👶": "baby",
		"👶🏻": "baby:t2",
		"👶🏼": "baby:t3",
		"👶🏽": "baby:t4",
		"👶🏾": "baby:t5",
		"👶🏿": "baby:t6",
		"🧒": "child",
		"🧒🏻": "child:t2",
		"🧒🏼": "child:t3",
		"🧒🏽": "child:t4",
		"🧒🏾": "child:t5",
		"🧒🏿": "child:t6",
		"👦": "boy",
		"👦🏻": "boy:t2",
		"👦🏼": "boy:t3",
		"👦🏽": "boy:t4",
		"👦🏾": "boy:t5",
		"👦🏿": "boy:t6",
		"👧": "girl",
		"👧🏻": "girl:t2",
		"👧🏼": "girl:t3",
		"👧🏽": "girl:t4",
		"👧🏾": "girl:t5",
		"👧🏿": "girl:t6",
		"🧑": "person",
		"🧑🏻": "person:t2",
		"🧑🏼": "person:t3",
		"🧑🏽": "person:t4",
		"🧑🏾": "person:t5",
		"🧑🏿": "person:t6",
		"👱": "person_blond_hair",
		"👱🏻": "person_blond_hair:t2",
		"👱🏼": "person_blond_hair:t3",
		"👱🏽": "person_blond_hair:t4",
		"👱🏾": "person_blond_hair:t5",
		"👱🏿": "person_blond_hair:t6",
		"👨": "man",
		"👨🏻": "man:t2",
		"👨🏼": "man:t3",
		"👨🏽": "man:t4",
		"👨🏾": "man:t5",
		"👨🏿": "man:t6",
		"🧔": "person_beard",
		"🧔🏻": "person_beard:t2",
		"🧔🏼": "person_beard:t3",
		"🧔🏽": "person_beard:t4",
		"🧔🏾": "person_beard:t5",
		"🧔🏿": "person_beard:t6",
		"🧔‍♂️": "man_beard",
		"🧔🏻‍♂️": "man_beard:t2",
		"🧔🏼‍♂️": "man_beard:t3",
		"🧔🏽‍♂️": "man_beard:t4",
		"🧔🏾‍♂️": "man_beard:t5",
		"🧔🏿‍♂️": "man_beard:t6",
		"🧔‍♀️": "woman_beard",
		"🧔🏻‍♀️": "woman_beard:t2",
		"🧔🏼‍♀️": "woman_beard:t3",
		"🧔🏽‍♀️": "woman_beard:t4",
		"🧔🏾‍♀️": "woman_beard:t5",
		"🧔🏿‍♀️": "woman_beard:t6",
		"👨‍🦰": "man_red_hair",
		"👨🏻‍🦰": "man_red_hair:t2",
		"👨🏼‍🦰": "man_red_hair:t3",
		"👨🏽‍🦰": "man_red_hair:t4",
		"👨🏾‍🦰": "man_red_hair:t5",
		"👨🏿‍🦰": "man_red_hair:t6",
		"👨‍🦱": "man_curly_hair",
		"👨🏻‍🦱": "man_curly_hair:t2",
		"👨🏼‍🦱": "man_curly_hair:t3",
		"👨🏽‍🦱": "man_curly_hair:t4",
		"👨🏾‍🦱": "man_curly_hair:t5",
		"👨🏿‍🦱": "man_curly_hair:t6",
		"👨‍🦳": "man_white_hair",
		"👨🏻‍🦳": "man_white_hair:t2",
		"👨🏼‍🦳": "man_white_hair:t3",
		"👨🏽‍🦳": "man_white_hair:t4",
		"👨🏾‍🦳": "man_white_hair:t5",
		"👨🏿‍🦳": "man_white_hair:t6",
		"👨‍🦲": "man_bald",
		"👨🏻‍🦲": "man_bald:t2",
		"👨🏼‍🦲": "man_bald:t3",
		"👨🏽‍🦲": "man_bald:t4",
		"👨🏾‍🦲": "man_bald:t5",
		"👨🏿‍🦲": "man_bald:t6",
		"👩": "woman",
		"👩🏻": "woman:t2",
		"👩🏼": "woman:t3",
		"👩🏽": "woman:t4",
		"👩🏾": "woman:t5",
		"👩🏿": "woman:t6",
		"👩‍🦰": "woman_red_hair",
		"👩🏻‍🦰": "woman_red_hair:t2",
		"👩🏼‍🦰": "woman_red_hair:t3",
		"👩🏽‍🦰": "woman_red_hair:t4",
		"👩🏾‍🦰": "woman_red_hair:t5",
		"👩🏿‍🦰": "woman_red_hair:t6",
		"🧑‍🦰": "person_red_hair",
		"🧑🏻‍🦰": "person_red_hair:t2",
		"🧑🏼‍🦰": "person_red_hair:t3",
		"🧑🏽‍🦰": "person_red_hair:t4",
		"🧑🏾‍🦰": "person_red_hair:t5",
		"🧑🏿‍🦰": "person_red_hair:t6",
		"👩‍🦱": "woman_curly_hair",
		"👩🏻‍🦱": "woman_curly_hair:t2",
		"👩🏼‍🦱": "woman_curly_hair:t3",
		"👩🏽‍🦱": "woman_curly_hair:t4",
		"👩🏾‍🦱": "woman_curly_hair:t5",
		"👩🏿‍🦱": "woman_curly_hair:t6",
		"🧑‍🦱": "person_curly_hair",
		"🧑🏻‍🦱": "person_curly_hair:t2",
		"🧑🏼‍🦱": "person_curly_hair:t3",
		"🧑🏽‍🦱": "person_curly_hair:t4",
		"🧑🏾‍🦱": "person_curly_hair:t5",
		"🧑🏿‍🦱": "person_curly_hair:t6",
		"👩‍🦳": "woman_white_hair",
		"👩🏻‍🦳": "woman_white_hair:t2",
		"👩🏼‍🦳": "woman_white_hair:t3",
		"👩🏽‍🦳": "woman_white_hair:t4",
		"👩🏾‍🦳": "woman_white_hair:t5",
		"👩🏿‍🦳": "woman_white_hair:t6",
		"🧑‍🦳": "person_white_hair",
		"🧑🏻‍🦳": "person_white_hair:t2",
		"🧑🏼‍🦳": "person_white_hair:t3",
		"🧑🏽‍🦳": "person_white_hair:t4",
		"🧑🏾‍🦳": "person_white_hair:t5",
		"🧑🏿‍🦳": "person_white_hair:t6",
		"👩‍🦲": "woman_bald",
		"👩🏻‍🦲": "woman_bald:t2",
		"👩🏼‍🦲": "woman_bald:t3",
		"👩🏽‍🦲": "woman_bald:t4",
		"👩🏾‍🦲": "woman_bald:t5",
		"👩🏿‍🦲": "woman_bald:t6",
		"🧑‍🦲": "person_bald",
		"🧑🏻‍🦲": "person_bald:t2",
		"🧑🏼‍🦲": "person_bald:t3",
		"🧑🏽‍🦲": "person_bald:t4",
		"🧑🏾‍🦲": "person_bald:t5",
		"🧑🏿‍🦲": "person_bald:t6",
		"👱‍♀️": "blonde_woman",
		"👱🏻‍♀️": "blonde_woman:t2",
		"👱🏼‍♀️": "blonde_woman:t3",
		"👱🏽‍♀️": "blonde_woman:t4",
		"👱🏾‍♀️": "blonde_woman:t5",
		"👱🏿‍♀️": "blonde_woman:t6",
		"👱‍♂️": "blonde_man",
		"👱🏻‍♂️": "blonde_man:t2",
		"👱🏼‍♂️": "blonde_man:t3",
		"👱🏽‍♂️": "blonde_man:t4",
		"👱🏾‍♂️": "blonde_man:t5",
		"👱🏿‍♂️": "blonde_man:t6",
		"🧓": "older_person",
		"🧓🏻": "older_person:t2",
		"🧓🏼": "older_person:t3",
		"🧓🏽": "older_person:t4",
		"🧓🏾": "older_person:t5",
		"🧓🏿": "older_person:t6",
		"👴": "old_man",
		"👴🏻": "old_man:t2",
		"👴🏼": "old_man:t3",
		"👴🏽": "old_man:t4",
		"👴🏾": "old_man:t5",
		"👴🏿": "old_man:t6",
		"👵": "old_woman",
		"👵🏻": "old_woman:t2",
		"👵🏼": "old_woman:t3",
		"👵🏽": "old_woman:t4",
		"👵🏾": "old_woman:t5",
		"👵🏿": "old_woman:t6",
		"🙍": "person_frowning",
		"🙍🏻": "person_frowning:t2",
		"🙍🏼": "person_frowning:t3",
		"🙍🏽": "person_frowning:t4",
		"🙍🏾": "person_frowning:t5",
		"🙍🏿": "person_frowning:t6",
		"🙍‍♂️": "man_frowning",
		"🙍🏻‍♂️": "man_frowning:t2",
		"🙍🏼‍♂️": "man_frowning:t3",
		"🙍🏽‍♂️": "man_frowning:t4",
		"🙍🏾‍♂️": "man_frowning:t5",
		"🙍🏿‍♂️": "man_frowning:t6",
		"🙍‍♀️": "woman_frowning",
		"🙍🏻‍♀️": "woman_frowning:t2",
		"🙍🏼‍♀️": "woman_frowning:t3",
		"🙍🏽‍♀️": "woman_frowning:t4",
		"🙍🏾‍♀️": "woman_frowning:t5",
		"🙍🏿‍♀️": "woman_frowning:t6",
		"🙎": "person_pouting",
		"🙎🏻": "person_pouting:t2",
		"🙎🏼": "person_pouting:t3",
		"🙎🏽": "person_pouting:t4",
		"🙎🏾": "person_pouting:t5",
		"🙎🏿": "person_pouting:t6",
		"🙎‍♂️": "man_pouting",
		"🙎🏻‍♂️": "man_pouting:t2",
		"🙎🏼‍♂️": "man_pouting:t3",
		"🙎🏽‍♂️": "man_pouting:t4",
		"🙎🏾‍♂️": "man_pouting:t5",
		"🙎🏿‍♂️": "man_pouting:t6",
		"🙎‍♀️": "woman_pouting",
		"🙎🏻‍♀️": "woman_pouting:t2",
		"🙎🏼‍♀️": "woman_pouting:t3",
		"🙎🏽‍♀️": "woman_pouting:t4",
		"🙎🏾‍♀️": "woman_pouting:t5",
		"🙎🏿‍♀️": "woman_pouting:t6",
		"🙅": "person_gesturing_no",
		"🙅🏻": "person_gesturing_no:t2",
		"🙅🏼": "person_gesturing_no:t3",
		"🙅🏽": "person_gesturing_no:t4",
		"🙅🏾": "person_gesturing_no:t5",
		"🙅🏿": "person_gesturing_no:t6",
		"🙅‍♂️": "man_gesturing_no",
		"🙅🏻‍♂️": "man_gesturing_no:t2",
		"🙅🏼‍♂️": "man_gesturing_no:t3",
		"🙅🏽‍♂️": "man_gesturing_no:t4",
		"🙅🏾‍♂️": "man_gesturing_no:t5",
		"🙅🏿‍♂️": "man_gesturing_no:t6",
		"🙅‍♀️": "woman_gesturing_no",
		"🙅🏻‍♀️": "woman_gesturing_no:t2",
		"🙅🏼‍♀️": "woman_gesturing_no:t3",
		"🙅🏽‍♀️": "woman_gesturing_no:t4",
		"🙅🏾‍♀️": "woman_gesturing_no:t5",
		"🙅🏿‍♀️": "woman_gesturing_no:t6",
		"🙆": "person_gesturing_ok",
		"🙆🏻": "person_gesturing_ok:t2",
		"🙆🏼": "person_gesturing_ok:t3",
		"🙆🏽": "person_gesturing_ok:t4",
		"🙆🏾": "person_gesturing_ok:t5",
		"🙆🏿": "person_gesturing_ok:t6",
		"🙆‍♂️": "man_gesturing_ok",
		"🙆🏻‍♂️": "man_gesturing_ok:t2",
		"🙆🏼‍♂️": "man_gesturing_ok:t3",
		"🙆🏽‍♂️": "man_gesturing_ok:t4",
		"🙆🏾‍♂️": "man_gesturing_ok:t5",
		"🙆🏿‍♂️": "man_gesturing_ok:t6",
		"🙆‍♀️": "woman_gesturing_ok",
		"🙆🏻‍♀️": "woman_gesturing_ok:t2",
		"🙆🏼‍♀️": "woman_gesturing_ok:t3",
		"🙆🏽‍♀️": "woman_gesturing_ok:t4",
		"🙆🏾‍♀️": "woman_gesturing_ok:t5",
		"🙆🏿‍♀️": "woman_gesturing_ok:t6",
		"💁": "person_tipping_hand",
		"💁🏻": "person_tipping_hand:t2",
		"💁🏼": "person_tipping_hand:t3",
		"💁🏽": "person_tipping_hand:t4",
		"💁🏾": "person_tipping_hand:t5",
		"💁🏿": "person_tipping_hand:t6",
		"💁‍♂️": "man_tipping_hand",
		"💁🏻‍♂️": "man_tipping_hand:t2",
		"💁🏼‍♂️": "man_tipping_hand:t3",
		"💁🏽‍♂️": "man_tipping_hand:t4",
		"💁🏾‍♂️": "man_tipping_hand:t5",
		"💁🏿‍♂️": "man_tipping_hand:t6",
		"💁‍♀️": "woman_tipping_hand",
		"💁🏻‍♀️": "woman_tipping_hand:t2",
		"💁🏼‍♀️": "woman_tipping_hand:t3",
		"💁🏽‍♀️": "woman_tipping_hand:t4",
		"💁🏾‍♀️": "woman_tipping_hand:t5",
		"💁🏿‍♀️": "woman_tipping_hand:t6",
		"🙋": "person_raising_hand",
		"🙋🏻": "person_raising_hand:t2",
		"🙋🏼": "person_raising_hand:t3",
		"🙋🏽": "person_raising_hand:t4",
		"🙋🏾": "person_raising_hand:t5",
		"🙋🏿": "person_raising_hand:t6",
		"🙋‍♂️": "man_raising_hand",
		"🙋🏻‍♂️": "man_raising_hand:t2",
		"🙋🏼‍♂️": "man_raising_hand:t3",
		"🙋🏽‍♂️": "man_raising_hand:t4",
		"🙋🏾‍♂️": "man_raising_hand:t5",
		"🙋🏿‍♂️": "man_raising_hand:t6",
		"🙋‍♀️": "woman_raising_hand",
		"🙋🏻‍♀️": "woman_raising_hand:t2",
		"🙋🏼‍♀️": "woman_raising_hand:t3",
		"🙋🏽‍♀️": "woman_raising_hand:t4",
		"🙋🏾‍♀️": "woman_raising_hand:t5",
		"🙋🏿‍♀️": "woman_raising_hand:t6",
		"🧏": "deaf_person",
		"🧏🏻": "deaf_person:t2",
		"🧏🏼": "deaf_person:t3",
		"🧏🏽": "deaf_person:t4",
		"🧏🏾": "deaf_person:t5",
		"🧏🏿": "deaf_person:t6",
		"🧏‍♂️": "deaf_man",
		"🧏🏻‍♂️": "deaf_man:t2",
		"🧏🏼‍♂️": "deaf_man:t3",
		"🧏🏽‍♂️": "deaf_man:t4",
		"🧏🏾‍♂️": "deaf_man:t5",
		"🧏🏿‍♂️": "deaf_man:t6",
		"🧏‍♀️": "deaf_woman",
		"🧏🏻‍♀️": "deaf_woman:t2",
		"🧏🏼‍♀️": "deaf_woman:t3",
		"🧏🏽‍♀️": "deaf_woman:t4",
		"🧏🏾‍♀️": "deaf_woman:t5",
		"🧏🏿‍♀️": "deaf_woman:t6",
		"🙇": "person_bowing",
		"🙇🏻": "person_bowing:t2",
		"🙇🏼": "person_bowing:t3",
		"🙇🏽": "person_bowing:t4",
		"🙇🏾": "person_bowing:t5",
		"🙇🏿": "person_bowing:t6",
		"🙇‍♂️": "man_bowing",
		"🙇🏻‍♂️": "man_bowing:t2",
		"🙇🏼‍♂️": "man_bowing:t3",
		"🙇🏽‍♂️": "man_bowing:t4",
		"🙇🏾‍♂️": "man_bowing:t5",
		"🙇🏿‍♂️": "man_bowing:t6",
		"🙇‍♀️": "woman_bowing",
		"🙇🏻‍♀️": "woman_bowing:t2",
		"🙇🏼‍♀️": "woman_bowing:t3",
		"🙇🏽‍♀️": "woman_bowing:t4",
		"🙇🏾‍♀️": "woman_bowing:t5",
		"🙇🏿‍♀️": "woman_bowing:t6",
		"🤦": "person_facepalming",
		"🤦🏻": "person_facepalming:t2",
		"🤦🏼": "person_facepalming:t3",
		"🤦🏽": "person_facepalming:t4",
		"🤦🏾": "person_facepalming:t5",
		"🤦🏿": "person_facepalming:t6",
		"🤦‍♂️": "man_facepalming",
		"🤦🏻‍♂️": "man_facepalming:t2",
		"🤦🏼‍♂️": "man_facepalming:t3",
		"🤦🏽‍♂️": "man_facepalming:t4",
		"🤦🏾‍♂️": "man_facepalming:t5",
		"🤦🏿‍♂️": "man_facepalming:t6",
		"🤦‍♀️": "woman_facepalming",
		"🤦🏻‍♀️": "woman_facepalming:t2",
		"🤦🏼‍♀️": "woman_facepalming:t3",
		"🤦🏽‍♀️": "woman_facepalming:t4",
		"🤦🏾‍♀️": "woman_facepalming:t5",
		"🤦🏿‍♀️": "woman_facepalming:t6",
		"🤷": "person_shrugging",
		"🤷🏻": "person_shrugging:t2",
		"🤷🏼": "person_shrugging:t3",
		"🤷🏽": "person_shrugging:t4",
		"🤷🏾": "person_shrugging:t5",
		"🤷🏿": "person_shrugging:t6",
		"🤷‍♂️": "man_shrugging",
		"🤷🏻‍♂️": "man_shrugging:t2",
		"🤷🏼‍♂️": "man_shrugging:t3",
		"🤷🏽‍♂️": "man_shrugging:t4",
		"🤷🏾‍♂️": "man_shrugging:t5",
		"🤷🏿‍♂️": "man_shrugging:t6",
		"🤷‍♀️": "woman_shrugging",
		"🤷🏻‍♀️": "woman_shrugging:t2",
		"🤷🏼‍♀️": "woman_shrugging:t3",
		"🤷🏽‍♀️": "woman_shrugging:t4",
		"🤷🏾‍♀️": "woman_shrugging:t5",
		"🤷🏿‍♀️": "woman_shrugging:t6",
		"🧑‍⚕️": "health_worker",
		"🧑🏻‍⚕️": "health_worker:t2",
		"🧑🏼‍⚕️": "health_worker:t3",
		"🧑🏽‍⚕️": "health_worker:t4",
		"🧑🏾‍⚕️": "health_worker:t5",
		"🧑🏿‍⚕️": "health_worker:t6",
		"👨‍⚕️": "man_health_worker",
		"👨🏻‍⚕️": "man_health_worker:t2",
		"👨🏼‍⚕️": "man_health_worker:t3",
		"👨🏽‍⚕️": "man_health_worker:t4",
		"👨🏾‍⚕️": "man_health_worker:t5",
		"👨🏿‍⚕️": "man_health_worker:t6",
		"👩‍⚕️": "woman_health_worker",
		"👩🏻‍⚕️": "woman_health_worker:t2",
		"👩🏼‍⚕️": "woman_health_worker:t3",
		"👩🏽‍⚕️": "woman_health_worker:t4",
		"👩🏾‍⚕️": "woman_health_worker:t5",
		"👩🏿‍⚕️": "woman_health_worker:t6",
		"🧑‍🎓": "student",
		"🧑🏻‍🎓": "student:t2",
		"🧑🏼‍🎓": "student:t3",
		"🧑🏽‍🎓": "student:t4",
		"🧑🏾‍🎓": "student:t5",
		"🧑🏿‍🎓": "student:t6",
		"👨‍🎓": "man_student",
		"👨🏻‍🎓": "man_student:t2",
		"👨🏼‍🎓": "man_student:t3",
		"👨🏽‍🎓": "man_student:t4",
		"👨🏾‍🎓": "man_student:t5",
		"👨🏿‍🎓": "man_student:t6",
		"👩‍🎓": "woman_student",
		"👩🏻‍🎓": "woman_student:t2",
		"👩🏼‍🎓": "woman_student:t3",
		"👩🏽‍🎓": "woman_student:t4",
		"👩🏾‍🎓": "woman_student:t5",
		"👩🏿‍🎓": "woman_student:t6",
		"🧑‍🏫": "teacher",
		"🧑🏻‍🏫": "teacher:t2",
		"🧑🏼‍🏫": "teacher:t3",
		"🧑🏽‍🏫": "teacher:t4",
		"🧑🏾‍🏫": "teacher:t5",
		"🧑🏿‍🏫": "teacher:t6",
		"👨‍🏫": "man_teacher",
		"👨🏻‍🏫": "man_teacher:t2",
		"👨🏼‍🏫": "man_teacher:t3",
		"👨🏽‍🏫": "man_teacher:t4",
		"👨🏾‍🏫": "man_teacher:t5",
		"👨🏿‍🏫": "man_teacher:t6",
		"👩‍🏫": "woman_teacher",
		"👩🏻‍🏫": "woman_teacher:t2",
		"👩🏼‍🏫": "woman_teacher:t3",
		"👩🏽‍🏫": "woman_teacher:t4",
		"👩🏾‍🏫": "woman_teacher:t5",
		"👩🏿‍🏫": "woman_teacher:t6",
		"🧑‍⚖️": "judge",
		"🧑🏻‍⚖️": "judge:t2",
		"🧑🏼‍⚖️": "judge:t3",
		"🧑🏽‍⚖️": "judge:t4",
		"🧑🏾‍⚖️": "judge:t5",
		"🧑🏿‍⚖️": "judge:t6",
		"👨‍⚖️": "man_judge",
		"👨🏻‍⚖️": "man_judge:t2",
		"👨🏼‍⚖️": "man_judge:t3",
		"👨🏽‍⚖️": "man_judge:t4",
		"👨🏾‍⚖️": "man_judge:t5",
		"👨🏿‍⚖️": "man_judge:t6",
		"👩‍⚖️": "woman_judge",
		"👩🏻‍⚖️": "woman_judge:t2",
		"👩🏼‍⚖️": "woman_judge:t3",
		"👩🏽‍⚖️": "woman_judge:t4",
		"👩🏾‍⚖️": "woman_judge:t5",
		"👩🏿‍⚖️": "woman_judge:t6",
		"🧑‍🌾": "farmer",
		"🧑🏻‍🌾": "farmer:t2",
		"🧑🏼‍🌾": "farmer:t3",
		"🧑🏽‍🌾": "farmer:t4",
		"🧑🏾‍🌾": "farmer:t5",
		"🧑🏿‍🌾": "farmer:t6",
		"👨‍🌾": "man_farmer",
		"👨🏻‍🌾": "man_farmer:t2",
		"👨🏼‍🌾": "man_farmer:t3",
		"👨🏽‍🌾": "man_farmer:t4",
		"👨🏾‍🌾": "man_farmer:t5",
		"👨🏿‍🌾": "man_farmer:t6",
		"👩‍🌾": "woman_farmer",
		"👩🏻‍🌾": "woman_farmer:t2",
		"👩🏼‍🌾": "woman_farmer:t3",
		"👩🏽‍🌾": "woman_farmer:t4",
		"👩🏾‍🌾": "woman_farmer:t5",
		"👩🏿‍🌾": "woman_farmer:t6",
		"🧑‍🍳": "cook",
		"🧑🏻‍🍳": "cook:t2",
		"🧑🏼‍🍳": "cook:t3",
		"🧑🏽‍🍳": "cook:t4",
		"🧑🏾‍🍳": "cook:t5",
		"🧑🏿‍🍳": "cook:t6",
		"👨‍🍳": "man_cook",
		"👨🏻‍🍳": "man_cook:t2",
		"👨🏼‍🍳": "man_cook:t3",
		"👨🏽‍🍳": "man_cook:t4",
		"👨🏾‍🍳": "man_cook:t5",
		"👨🏿‍🍳": "man_cook:t6",
		"👩‍🍳": "woman_cook",
		"👩🏻‍🍳": "woman_cook:t2",
		"👩🏼‍🍳": "woman_cook:t3",
		"👩🏽‍🍳": "woman_cook:t4",
		"👩🏾‍🍳": "woman_cook:t5",
		"👩🏿‍🍳": "woman_cook:t6",
		"🧑‍🔧": "mechanic",
		"🧑🏻‍🔧": "mechanic:t2",
		"🧑🏼‍🔧": "mechanic:t3",
		"🧑🏽‍🔧": "mechanic:t4",
		"🧑🏾‍🔧": "mechanic:t5",
		"🧑🏿‍🔧": "mechanic:t6",
		"👨‍🔧": "man_mechanic",
		"👨🏻‍🔧": "man_mechanic:t2",
		"👨🏼‍🔧": "man_mechanic:t3",
		"👨🏽‍🔧": "man_mechanic:t4",
		"👨🏾‍🔧": "man_mechanic:t5",
		"👨🏿‍🔧": "man_mechanic:t6",
		"👩‍🔧": "woman_mechanic",
		"👩🏻‍🔧": "woman_mechanic:t2",
		"👩🏼‍🔧": "woman_mechanic:t3",
		"👩🏽‍🔧": "woman_mechanic:t4",
		"👩🏾‍🔧": "woman_mechanic:t5",
		"👩🏿‍🔧": "woman_mechanic:t6",
		"🧑‍🏭": "factory_worker",
		"🧑🏻‍🏭": "factory_worker:t2",
		"🧑🏼‍🏭": "factory_worker:t3",
		"🧑🏽‍🏭": "factory_worker:t4",
		"🧑🏾‍🏭": "factory_worker:t5",
		"🧑🏿‍🏭": "factory_worker:t6",
		"👨‍🏭": "man_factory_worker",
		"👨🏻‍🏭": "man_factory_worker:t2",
		"👨🏼‍🏭": "man_factory_worker:t3",
		"👨🏽‍🏭": "man_factory_worker:t4",
		"👨🏾‍🏭": "man_factory_worker:t5",
		"👨🏿‍🏭": "man_factory_worker:t6",
		"👩‍🏭": "woman_factory_worker",
		"👩🏻‍🏭": "woman_factory_worker:t2",
		"👩🏼‍🏭": "woman_factory_worker:t3",
		"👩🏽‍🏭": "woman_factory_worker:t4",
		"👩🏾‍🏭": "woman_factory_worker:t5",
		"👩🏿‍🏭": "woman_factory_worker:t6",
		"🧑‍💼": "office_worker",
		"🧑🏻‍💼": "office_worker:t2",
		"🧑🏼‍💼": "office_worker:t3",
		"🧑🏽‍💼": "office_worker:t4",
		"🧑🏾‍💼": "office_worker:t5",
		"🧑🏿‍💼": "office_worker:t6",
		"👨‍💼": "man_office_worker",
		"👨🏻‍💼": "man_office_worker:t2",
		"👨🏼‍💼": "man_office_worker:t3",
		"👨🏽‍💼": "man_office_worker:t4",
		"👨🏾‍💼": "man_office_worker:t5",
		"👨🏿‍💼": "man_office_worker:t6",
		"👩‍💼": "woman_office_worker",
		"👩🏻‍💼": "woman_office_worker:t2",
		"👩🏼‍💼": "woman_office_worker:t3",
		"👩🏽‍💼": "woman_office_worker:t4",
		"👩🏾‍💼": "woman_office_worker:t5",
		"👩🏿‍💼": "woman_office_worker:t6",
		"🧑‍🔬": "scientist",
		"🧑🏻‍🔬": "scientist:t2",
		"🧑🏼‍🔬": "scientist:t3",
		"🧑🏽‍🔬": "scientist:t4",
		"🧑🏾‍🔬": "scientist:t5",
		"🧑🏿‍🔬": "scientist:t6",
		"👨‍🔬": "man_scientist",
		"👨🏻‍🔬": "man_scientist:t2",
		"👨🏼‍🔬": "man_scientist:t3",
		"👨🏽‍🔬": "man_scientist:t4",
		"👨🏾‍🔬": "man_scientist:t5",
		"👨🏿‍🔬": "man_scientist:t6",
		"👩‍🔬": "woman_scientist",
		"👩🏻‍🔬": "woman_scientist:t2",
		"👩🏼‍🔬": "woman_scientist:t3",
		"👩🏽‍🔬": "woman_scientist:t4",
		"👩🏾‍🔬": "woman_scientist:t5",
		"👩🏿‍🔬": "woman_scientist:t6",
		"🧑‍💻": "technologist",
		"🧑🏻‍💻": "technologist:t2",
		"🧑🏼‍💻": "technologist:t3",
		"🧑🏽‍💻": "technologist:t4",
		"🧑🏾‍💻": "technologist:t5",
		"🧑🏿‍💻": "technologist:t6",
		"👨‍💻": "man_technologist",
		"👨🏻‍💻": "man_technologist:t2",
		"👨🏼‍💻": "man_technologist:t3",
		"👨🏽‍💻": "man_technologist:t4",
		"👨🏾‍💻": "man_technologist:t5",
		"👨🏿‍💻": "man_technologist:t6",
		"👩‍💻": "woman_technologist",
		"👩🏻‍💻": "woman_technologist:t2",
		"👩🏼‍💻": "woman_technologist:t3",
		"👩🏽‍💻": "woman_technologist:t4",
		"👩🏾‍💻": "woman_technologist:t5",
		"👩🏿‍💻": "woman_technologist:t6",
		"🧑‍🎤": "singer",
		"🧑🏻‍🎤": "singer:t2",
		"🧑🏼‍🎤": "singer:t3",
		"🧑🏽‍🎤": "singer:t4",
		"🧑🏾‍🎤": "singer:t5",
		"🧑🏿‍🎤": "singer:t6",
		"👨‍🎤": "man_singer",
		"👨🏻‍🎤": "man_singer:t2",
		"👨🏼‍🎤": "man_singer:t3",
		"👨🏽‍🎤": "man_singer:t4",
		"👨🏾‍🎤": "man_singer:t5",
		"👨🏿‍🎤": "man_singer:t6",
		"👩‍🎤": "woman_singer",
		"👩🏻‍🎤": "woman_singer:t2",
		"👩🏼‍🎤": "woman_singer:t3",
		"👩🏽‍🎤": "woman_singer:t4",
		"👩🏾‍🎤": "woman_singer:t5",
		"👩🏿‍🎤": "woman_singer:t6",
		"🧑‍🎨": "artist",
		"🧑🏻‍🎨": "artist:t2",
		"🧑🏼‍🎨": "artist:t3",
		"🧑🏽‍🎨": "artist:t4",
		"🧑🏾‍🎨": "artist:t5",
		"🧑🏿‍🎨": "artist:t6",
		"👨‍🎨": "man_artist",
		"👨🏻‍🎨": "man_artist:t2",
		"👨🏼‍🎨": "man_artist:t3",
		"👨🏽‍🎨": "man_artist:t4",
		"👨🏾‍🎨": "man_artist:t5",
		"👨🏿‍🎨": "man_artist:t6",
		"👩‍🎨": "woman_artist",
		"👩🏻‍🎨": "woman_artist:t2",
		"👩🏼‍🎨": "woman_artist:t3",
		"👩🏽‍🎨": "woman_artist:t4",
		"👩🏾‍🎨": "woman_artist:t5",
		"👩🏿‍🎨": "woman_artist:t6",
		"🧑‍✈️": "pilot",
		"🧑🏻‍✈️": "pilot:t2",
		"🧑🏼‍✈️": "pilot:t3",
		"🧑🏽‍✈️": "pilot:t4",
		"🧑🏾‍✈️": "pilot:t5",
		"🧑🏿‍✈️": "pilot:t6",
		"👨‍✈️": "man_pilot",
		"👨🏻‍✈️": "man_pilot:t2",
		"👨🏼‍✈️": "man_pilot:t3",
		"👨🏽‍✈️": "man_pilot:t4",
		"👨🏾‍✈️": "man_pilot:t5",
		"👨🏿‍✈️": "man_pilot:t6",
		"👩‍✈️": "woman_pilot",
		"👩🏻‍✈️": "woman_pilot:t2",
		"👩🏼‍✈️": "woman_pilot:t3",
		"👩🏽‍✈️": "woman_pilot:t4",
		"👩🏾‍✈️": "woman_pilot:t5",
		"👩🏿‍✈️": "woman_pilot:t6",
		"🧑‍🚀": "astronaut",
		"🧑🏻‍🚀": "astronaut:t2",
		"🧑🏼‍🚀": "astronaut:t3",
		"🧑🏽‍🚀": "astronaut:t4",
		"🧑🏾‍🚀": "astronaut:t5",
		"🧑🏿‍🚀": "astronaut:t6",
		"👨‍🚀": "man_astronaut",
		"👨🏻‍🚀": "man_astronaut:t2",
		"👨🏼‍🚀": "man_astronaut:t3",
		"👨🏽‍🚀": "man_astronaut:t4",
		"👨🏾‍🚀": "man_astronaut:t5",
		"👨🏿‍🚀": "man_astronaut:t6",
		"👩‍🚀": "woman_astronaut",
		"👩🏻‍🚀": "woman_astronaut:t2",
		"👩🏼‍🚀": "woman_astronaut:t3",
		"👩🏽‍🚀": "woman_astronaut:t4",
		"👩🏾‍🚀": "woman_astronaut:t5",
		"👩🏿‍🚀": "woman_astronaut:t6",
		"🧑‍🚒": "firefighter",
		"🧑🏻‍🚒": "firefighter:t2",
		"🧑🏼‍🚒": "firefighter:t3",
		"🧑🏽‍🚒": "firefighter:t4",
		"🧑🏾‍🚒": "firefighter:t5",
		"🧑🏿‍🚒": "firefighter:t6",
		"👨‍🚒": "man_firefighter",
		"👨🏻‍🚒": "man_firefighter:t2",
		"👨🏼‍🚒": "man_firefighter:t3",
		"👨🏽‍🚒": "man_firefighter:t4",
		"👨🏾‍🚒": "man_firefighter:t5",
		"👨🏿‍🚒": "man_firefighter:t6",
		"👩‍🚒": "woman_firefighter",
		"👩🏻‍🚒": "woman_firefighter:t2",
		"👩🏼‍🚒": "woman_firefighter:t3",
		"👩🏽‍🚒": "woman_firefighter:t4",
		"👩🏾‍🚒": "woman_firefighter:t5",
		"👩🏿‍🚒": "woman_firefighter:t6",
		"👮": "police_officer",
		"👮🏻": "police_officer:t2",
		"👮🏼": "police_officer:t3",
		"👮🏽": "police_officer:t4",
		"👮🏾": "police_officer:t5",
		"👮🏿": "police_officer:t6",
		"👮‍♂️": "man_police_officer",
		"👮🏻‍♂️": "man_police_officer:t2",
		"👮🏼‍♂️": "man_police_officer:t3",
		"👮🏽‍♂️": "man_police_officer:t4",
		"👮🏾‍♂️": "man_police_officer:t5",
		"👮🏿‍♂️": "man_police_officer:t6",
		"👮‍♀️": "woman_police_officer",
		"👮🏻‍♀️": "woman_police_officer:t2",
		"👮🏼‍♀️": "woman_police_officer:t3",
		"👮🏽‍♀️": "woman_police_officer:t4",
		"👮🏾‍♀️": "woman_police_officer:t5",
		"👮🏿‍♀️": "woman_police_officer:t6",
		"🕵": "detective",
		"🕵🏻": "detective:t2",
		"🕵🏼": "detective:t3",
		"🕵🏽": "detective:t4",
		"🕵🏾": "detective:t5",
		"🕵🏿": "detective:t6",
		"🕵️‍♂️": "man_detective",
		"🕵🏻‍♂️": "man_detective:t2",
		"🕵🏼‍♂️": "man_detective:t3",
		"🕵🏽‍♂️": "man_detective:t4",
		"🕵🏾‍♂️": "man_detective:t5",
		"🕵🏿‍♂️": "man_detective:t6",
		"🕵️‍♀️": "woman_detective",
		"🕵🏻‍♀️": "woman_detective:t2",
		"🕵🏼‍♀️": "woman_detective:t3",
		"🕵🏽‍♀️": "woman_detective:t4",
		"🕵🏾‍♀️": "woman_detective:t5",
		"🕵🏿‍♀️": "woman_detective:t6",
		"💂": "guard",
		"💂🏻": "guard:t2",
		"💂🏼": "guard:t3",
		"💂🏽": "guard:t4",
		"💂🏾": "guard:t5",
		"💂🏿": "guard:t6",
		"💂‍♂️": "man_guard",
		"💂🏻‍♂️": "man_guard:t2",
		"💂🏼‍♂️": "man_guard:t3",
		"💂🏽‍♂️": "man_guard:t4",
		"💂🏾‍♂️": "man_guard:t5",
		"💂🏿‍♂️": "man_guard:t6",
		"💂‍♀️": "woman_guard",
		"💂🏻‍♀️": "woman_guard:t2",
		"💂🏼‍♀️": "woman_guard:t3",
		"💂🏽‍♀️": "woman_guard:t4",
		"💂🏾‍♀️": "woman_guard:t5",
		"💂🏿‍♀️": "woman_guard:t6",
		"🥷": "ninja",
		"🥷🏻": "ninja:t2",
		"🥷🏼": "ninja:t3",
		"🥷🏽": "ninja:t4",
		"🥷🏾": "ninja:t5",
		"🥷🏿": "ninja:t6",
		"👷": "construction_worker",
		"👷🏻": "construction_worker:t2",
		"👷🏼": "construction_worker:t3",
		"👷🏽": "construction_worker:t4",
		"👷🏾": "construction_worker:t5",
		"👷🏿": "construction_worker:t6",
		"👷‍♂️": "construction_worker_man",
		"👷🏻‍♂️": "construction_worker_man:t2",
		"👷🏼‍♂️": "construction_worker_man:t3",
		"👷🏽‍♂️": "construction_worker_man:t4",
		"👷🏾‍♂️": "construction_worker_man:t5",
		"👷🏿‍♂️": "construction_worker_man:t6",
		"👷‍♀️": "construction_worker_woman",
		"👷🏻‍♀️": "construction_worker_woman:t2",
		"👷🏼‍♀️": "construction_worker_woman:t3",
		"👷🏽‍♀️": "construction_worker_woman:t4",
		"👷🏾‍♀️": "construction_worker_woman:t5",
		"👷🏿‍♀️": "construction_worker_woman:t6",
		"🫅": "person_with_crown",
		"🫅🏻": "person_with_crown:t2",
		"🫅🏼": "person_with_crown:t3",
		"🫅🏽": "person_with_crown:t4",
		"🫅🏾": "person_with_crown:t5",
		"🫅🏿": "person_with_crown:t6",
		"🤴": "prince",
		"🤴🏻": "prince:t2",
		"🤴🏼": "prince:t3",
		"🤴🏽": "prince:t4",
		"🤴🏾": "prince:t5",
		"🤴🏿": "prince:t6",
		"👸": "princess",
		"👸🏻": "princess:t2",
		"👸🏼": "princess:t3",
		"👸🏽": "princess:t4",
		"👸🏾": "princess:t5",
		"👸🏿": "princess:t6",
		"👳": "person_wearing_turban",
		"👳🏻": "person_wearing_turban:t2",
		"👳🏼": "person_wearing_turban:t3",
		"👳🏽": "person_wearing_turban:t4",
		"👳🏾": "person_wearing_turban:t5",
		"👳🏿": "person_wearing_turban:t6",
		"👳‍♂️": "man_wearing_turban",
		"👳🏻‍♂️": "man_wearing_turban:t2",
		"👳🏼‍♂️": "man_wearing_turban:t3",
		"👳🏽‍♂️": "man_wearing_turban:t4",
		"👳🏾‍♂️": "man_wearing_turban:t5",
		"👳🏿‍♂️": "man_wearing_turban:t6",
		"👳‍♀️": "woman_wearing_turban",
		"👳🏻‍♀️": "woman_wearing_turban:t2",
		"👳🏼‍♀️": "woman_wearing_turban:t3",
		"👳🏽‍♀️": "woman_wearing_turban:t4",
		"👳🏾‍♀️": "woman_wearing_turban:t5",
		"👳🏿‍♀️": "woman_wearing_turban:t6",
		"👲": "person_with_skullcap",
		"👲🏻": "person_with_skullcap:t2",
		"👲🏼": "person_with_skullcap:t3",
		"👲🏽": "person_with_skullcap:t4",
		"👲🏾": "person_with_skullcap:t5",
		"👲🏿": "person_with_skullcap:t6",
		"🧕": "woman_with_headscarf",
		"🧕🏻": "woman_with_headscarf:t2",
		"🧕🏼": "woman_with_headscarf:t3",
		"🧕🏽": "woman_with_headscarf:t4",
		"🧕🏾": "woman_with_headscarf:t5",
		"🧕🏿": "woman_with_headscarf:t6",
		"🤵": "person_in_tuxedo",
		"🤵🏻": "person_in_tuxedo:t2",
		"🤵🏼": "person_in_tuxedo:t3",
		"🤵🏽": "person_in_tuxedo:t4",
		"🤵🏾": "person_in_tuxedo:t5",
		"🤵🏿": "person_in_tuxedo:t6",
		"🤵‍♂️": "man_in_tuxedo",
		"🤵🏻‍♂️": "man_in_tuxedo:t2",
		"🤵🏼‍♂️": "man_in_tuxedo:t3",
		"🤵🏽‍♂️": "man_in_tuxedo:t4",
		"🤵🏾‍♂️": "man_in_tuxedo:t5",
		"🤵🏿‍♂️": "man_in_tuxedo:t6",
		"🤵‍♀️": "woman_in_tuxedo",
		"🤵🏻‍♀️": "woman_in_tuxedo:t2",
		"🤵🏼‍♀️": "woman_in_tuxedo:t3",
		"🤵🏽‍♀️": "woman_in_tuxedo:t4",
		"🤵🏾‍♀️": "woman_in_tuxedo:t5",
		"🤵🏿‍♀️": "woman_in_tuxedo:t6",
		"👰": "person_with_veil",
		"👰🏻": "person_with_veil:t2",
		"👰🏼": "person_with_veil:t3",
		"👰🏽": "person_with_veil:t4",
		"👰🏾": "person_with_veil:t5",
		"👰🏿": "person_with_veil:t6",
		"👰‍♂️": "man_with_veil",
		"👰🏻‍♂️": "man_with_veil:t2",
		"👰🏼‍♂️": "man_with_veil:t3",
		"👰🏽‍♂️": "man_with_veil:t4",
		"👰🏾‍♂️": "man_with_veil:t5",
		"👰🏿‍♂️": "man_with_veil:t6",
		"👰‍♀️": "woman_with_veil",
		"👰🏻‍♀️": "woman_with_veil:t2",
		"👰🏼‍♀️": "woman_with_veil:t3",
		"👰🏽‍♀️": "woman_with_veil:t4",
		"👰🏾‍♀️": "woman_with_veil:t5",
		"👰🏿‍♀️": "woman_with_veil:t6",
		"🤰": "pregnant_woman",
		"🤰🏻": "pregnant_woman:t2",
		"🤰🏼": "pregnant_woman:t3",
		"🤰🏽": "pregnant_woman:t4",
		"🤰🏾": "pregnant_woman:t5",
		"🤰🏿": "pregnant_woman:t6",
		"🫃": "pregnant_man",
		"🫃🏻": "pregnant_man:t2",
		"🫃🏼": "pregnant_man:t3",
		"🫃🏽": "pregnant_man:t4",
		"🫃🏾": "pregnant_man:t5",
		"🫃🏿": "pregnant_man:t6",
		"🫄": "pregnant_person",
		"🫄🏻": "pregnant_person:t2",
		"🫄🏼": "pregnant_person:t3",
		"🫄🏽": "pregnant_person:t4",
		"🫄🏾": "pregnant_person:t5",
		"🫄🏿": "pregnant_person:t6",
		"🤱": "breast_feeding",
		"🤱🏻": "breast_feeding:t2",
		"🤱🏼": "breast_feeding:t3",
		"🤱🏽": "breast_feeding:t4",
		"🤱🏾": "breast_feeding:t5",
		"🤱🏿": "breast_feeding:t6",
		"👩‍🍼": "woman_feeding_baby",
		"👩🏻‍🍼": "woman_feeding_baby:t2",
		"👩🏼‍🍼": "woman_feeding_baby:t3",
		"👩🏽‍🍼": "woman_feeding_baby:t4",
		"👩🏾‍🍼": "woman_feeding_baby:t5",
		"👩🏿‍🍼": "woman_feeding_baby:t6",
		"👨‍🍼": "man_feeding_baby",
		"👨🏻‍🍼": "man_feeding_baby:t2",
		"👨🏼‍🍼": "man_feeding_baby:t3",
		"👨🏽‍🍼": "man_feeding_baby:t4",
		"👨🏾‍🍼": "man_feeding_baby:t5",
		"👨🏿‍🍼": "man_feeding_baby:t6",
		"🧑‍🍼": "person_feeding_baby",
		"🧑🏻‍🍼": "person_feeding_baby:t2",
		"🧑🏼‍🍼": "person_feeding_baby:t3",
		"🧑🏽‍🍼": "person_feeding_baby:t4",
		"🧑🏾‍🍼": "person_feeding_baby:t5",
		"🧑🏿‍🍼": "person_feeding_baby:t6",
		"👼": "baby_angel",
		"👼🏻": "baby_angel:t2",
		"👼🏼": "baby_angel:t3",
		"👼🏽": "baby_angel:t4",
		"👼🏾": "baby_angel:t5",
		"👼🏿": "baby_angel:t6",
		"🎅": "santa_claus",
		"🎅🏻": "santa_claus:t2",
		"🎅🏼": "santa_claus:t3",
		"🎅🏽": "santa_claus:t4",
		"🎅🏾": "santa_claus:t5",
		"🎅🏿": "santa_claus:t6",
		"🤶": "mrs_claus",
		"🤶🏻": "mrs_claus:t2",
		"🤶🏼": "mrs_claus:t3",
		"🤶🏽": "mrs_claus:t4",
		"🤶🏾": "mrs_claus:t5",
		"🤶🏿": "mrs_claus:t6",
		"🧑‍🎄": "mx_claus",
		"🧑🏻‍🎄": "mx_claus:t2",
		"🧑🏼‍🎄": "mx_claus:t3",
		"🧑🏽‍🎄": "mx_claus:t4",
		"🧑🏾‍🎄": "mx_claus:t5",
		"🧑🏿‍🎄": "mx_claus:t6",
		"🦸": "superhero",
		"🦸🏻": "superhero:t2",
		"🦸🏼": "superhero:t3",
		"🦸🏽": "superhero:t4",
		"🦸🏾": "superhero:t5",
		"🦸🏿": "superhero:t6",
		"🦸‍♂️": "man_superhero",
		"🦸🏻‍♂️": "man_superhero:t2",
		"🦸🏼‍♂️": "man_superhero:t3",
		"🦸🏽‍♂️": "man_superhero:t4",
		"🦸🏾‍♂️": "man_superhero:t5",
		"🦸🏿‍♂️": "man_superhero:t6",
		"🦸‍♀️": "woman_superhero",
		"🦸🏻‍♀️": "woman_superhero:t2",
		"🦸🏼‍♀️": "woman_superhero:t3",
		"🦸🏽‍♀️": "woman_superhero:t4",
		"🦸🏾‍♀️": "woman_superhero:t5",
		"🦸🏿‍♀️": "woman_superhero:t6",
		"🦹": "supervillain",
		"🦹🏻": "supervillain:t2",
		"🦹🏼": "supervillain:t3",
		"🦹🏽": "supervillain:t4",
		"🦹🏾": "supervillain:t5",
		"🦹🏿": "supervillain:t6",
		"🦹‍♂️": "man_supervillain",
		"🦹🏻‍♂️": "man_supervillain:t2",
		"🦹🏼‍♂️": "man_supervillain:t3",
		"🦹🏽‍♂️": "man_supervillain:t4",
		"🦹🏾‍♂️": "man_supervillain:t5",
		"🦹🏿‍♂️": "man_supervillain:t6",
		"🦹‍♀️": "woman_supervillain",
		"🦹🏻‍♀️": "woman_supervillain:t2",
		"🦹🏼‍♀️": "woman_supervillain:t3",
		"🦹🏽‍♀️": "woman_supervillain:t4",
		"🦹🏾‍♀️": "woman_supervillain:t5",
		"🦹🏿‍♀️": "woman_supervillain:t6",
		"🧙": "mage",
		"🧙🏻": "mage:t2",
		"🧙🏼": "mage:t3",
		"🧙🏽": "mage:t4",
		"🧙🏾": "mage:t5",
		"🧙🏿": "mage:t6",
		"🧙‍♂️": "man_mage",
		"🧙🏻‍♂️": "man_mage:t2",
		"🧙🏼‍♂️": "man_mage:t3",
		"🧙🏽‍♂️": "man_mage:t4",
		"🧙🏾‍♂️": "man_mage:t5",
		"🧙🏿‍♂️": "man_mage:t6",
		"🧙‍♀️": "woman_mage",
		"🧙🏻‍♀️": "woman_mage:t2",
		"🧙🏼‍♀️": "woman_mage:t3",
		"🧙🏽‍♀️": "woman_mage:t4",
		"🧙🏾‍♀️": "woman_mage:t5",
		"🧙🏿‍♀️": "woman_mage:t6",
		"🧚": "fairy",
		"🧚🏻": "fairy:t2",
		"🧚🏼": "fairy:t3",
		"🧚🏽": "fairy:t4",
		"🧚🏾": "fairy:t5",
		"🧚🏿": "fairy:t6",
		"🧚‍♂️": "man_fairy",
		"🧚🏻‍♂️": "man_fairy:t2",
		"🧚🏼‍♂️": "man_fairy:t3",
		"🧚🏽‍♂️": "man_fairy:t4",
		"🧚🏾‍♂️": "man_fairy:t5",
		"🧚🏿‍♂️": "man_fairy:t6",
		"🧚‍♀️": "woman_fairy",
		"🧚🏻‍♀️": "woman_fairy:t2",
		"🧚🏼‍♀️": "woman_fairy:t3",
		"🧚🏽‍♀️": "woman_fairy:t4",
		"🧚🏾‍♀️": "woman_fairy:t5",
		"🧚🏿‍♀️": "woman_fairy:t6",
		"🧛": "vampire",
		"🧛🏻": "vampire:t2",
		"🧛🏼": "vampire:t3",
		"🧛🏽": "vampire:t4",
		"🧛🏾": "vampire:t5",
		"🧛🏿": "vampire:t6",
		"🧛‍♂️": "man_vampire",
		"🧛🏻‍♂️": "man_vampire:t2",
		"🧛🏼‍♂️": "man_vampire:t3",
		"🧛🏽‍♂️": "man_vampire:t4",
		"🧛🏾‍♂️": "man_vampire:t5",
		"🧛🏿‍♂️": "man_vampire:t6",
		"🧛‍♀️": "woman_vampire",
		"🧛🏻‍♀️": "woman_vampire:t2",
		"🧛🏼‍♀️": "woman_vampire:t3",
		"🧛🏽‍♀️": "woman_vampire:t4",
		"🧛🏾‍♀️": "woman_vampire:t5",
		"🧛🏿‍♀️": "woman_vampire:t6",
		"🧜": "merperson",
		"🧜🏻": "merperson:t2",
		"🧜🏼": "merperson:t3",
		"🧜🏽": "merperson:t4",
		"🧜🏾": "merperson:t5",
		"🧜🏿": "merperson:t6",
		"🧜‍♂️": "merman",
		"🧜🏻‍♂️": "merman:t2",
		"🧜🏼‍♂️": "merman:t3",
		"🧜🏽‍♂️": "merman:t4",
		"🧜🏾‍♂️": "merman:t5",
		"🧜🏿‍♂️": "merman:t6",
		"🧜‍♀️": "mermaid",
		"🧜🏻‍♀️": "mermaid:t2",
		"🧜🏼‍♀️": "mermaid:t3",
		"🧜🏽‍♀️": "mermaid:t4",
		"🧜🏾‍♀️": "mermaid:t5",
		"🧜🏿‍♀️": "mermaid:t6",
		"🧝": "elf",
		"🧝🏻": "elf:t2",
		"🧝🏼": "elf:t3",
		"🧝🏽": "elf:t4",
		"🧝🏾": "elf:t5",
		"🧝🏿": "elf:t6",
		"🧝‍♂️": "man_elf",
		"🧝🏻‍♂️": "man_elf:t2",
		"🧝🏼‍♂️": "man_elf:t3",
		"🧝🏽‍♂️": "man_elf:t4",
		"🧝🏾‍♂️": "man_elf:t5",
		"🧝🏿‍♂️": "man_elf:t6",
		"🧝‍♀️": "woman_elf",
		"🧝🏻‍♀️": "woman_elf:t2",
		"🧝🏼‍♀️": "woman_elf:t3",
		"🧝🏽‍♀️": "woman_elf:t4",
		"🧝🏾‍♀️": "woman_elf:t5",
		"🧝🏿‍♀️": "woman_elf:t6",
		"🧞": "genie",
		"🧞‍♂️": "man_genie",
		"🧞‍♀️": "woman_genie",
		"🧟": "zombie",
		"🧟‍♂️": "man_zombie",
		"🧟‍♀️": "woman_zombie",
		"🧌": "troll",
		"🫈": "hairy_creature",
		"💆": "person_getting_massage",
		"💆🏻": "person_getting_massage:t2",
		"💆🏼": "person_getting_massage:t3",
		"💆🏽": "person_getting_massage:t4",
		"💆🏾": "person_getting_massage:t5",
		"💆🏿": "person_getting_massage:t6",
		"💆‍♂️": "man_getting_massage",
		"💆🏻‍♂️": "man_getting_massage:t2",
		"💆🏼‍♂️": "man_getting_massage:t3",
		"💆🏽‍♂️": "man_getting_massage:t4",
		"💆🏾‍♂️": "man_getting_massage:t5",
		"💆🏿‍♂️": "man_getting_massage:t6",
		"💆‍♀️": "woman_getting_massage",
		"💆🏻‍♀️": "woman_getting_massage:t2",
		"💆🏼‍♀️": "woman_getting_massage:t3",
		"💆🏽‍♀️": "woman_getting_massage:t4",
		"💆🏾‍♀️": "woman_getting_massage:t5",
		"💆🏿‍♀️": "woman_getting_massage:t6",
		"💇": "person_getting_haircut",
		"💇🏻": "person_getting_haircut:t2",
		"💇🏼": "person_getting_haircut:t3",
		"💇🏽": "person_getting_haircut:t4",
		"💇🏾": "person_getting_haircut:t5",
		"💇🏿": "person_getting_haircut:t6",
		"💇‍♂️": "man_getting_haircut",
		"💇🏻‍♂️": "man_getting_haircut:t2",
		"💇🏼‍♂️": "man_getting_haircut:t3",
		"💇🏽‍♂️": "man_getting_haircut:t4",
		"💇🏾‍♂️": "man_getting_haircut:t5",
		"💇🏿‍♂️": "man_getting_haircut:t6",
		"💇‍♀️": "woman_getting_haircut",
		"💇🏻‍♀️": "woman_getting_haircut:t2",
		"💇🏼‍♀️": "woman_getting_haircut:t3",
		"💇🏽‍♀️": "woman_getting_haircut:t4",
		"💇🏾‍♀️": "woman_getting_haircut:t5",
		"💇🏿‍♀️": "woman_getting_haircut:t6",
		"🚶": "person_walking",
		"🚶🏻": "person_walking:t2",
		"🚶🏼": "person_walking:t3",
		"🚶🏽": "person_walking:t4",
		"🚶🏾": "person_walking:t5",
		"🚶🏿": "person_walking:t6",
		"🚶‍♂️": "man_walking",
		"🚶🏻‍♂️": "man_walking:t2",
		"🚶🏼‍♂️": "man_walking:t3",
		"🚶🏽‍♂️": "man_walking:t4",
		"🚶🏾‍♂️": "man_walking:t5",
		"🚶🏿‍♂️": "man_walking:t6",
		"🚶‍♀️": "woman_walking",
		"🚶🏻‍♀️": "woman_walking:t2",
		"🚶🏼‍♀️": "woman_walking:t3",
		"🚶🏽‍♀️": "woman_walking:t4",
		"🚶🏾‍♀️": "woman_walking:t5",
		"🚶🏿‍♀️": "woman_walking:t6",
		"🧍": "person_standing",
		"🧍🏻": "person_standing:t2",
		"🧍🏼": "person_standing:t3",
		"🧍🏽": "person_standing:t4",
		"🧍🏾": "person_standing:t5",
		"🧍🏿": "person_standing:t6",
		"🧍‍♂️": "man_standing",
		"🧍🏻‍♂️": "man_standing:t2",
		"🧍🏼‍♂️": "man_standing:t3",
		"🧍🏽‍♂️": "man_standing:t4",
		"🧍🏾‍♂️": "man_standing:t5",
		"🧍🏿‍♂️": "man_standing:t6",
		"🧍‍♀️": "woman_standing",
		"🧍🏻‍♀️": "woman_standing:t2",
		"🧍🏼‍♀️": "woman_standing:t3",
		"🧍🏽‍♀️": "woman_standing:t4",
		"🧍🏾‍♀️": "woman_standing:t5",
		"🧍🏿‍♀️": "woman_standing:t6",
		"🧎": "person_kneeling",
		"🧎🏻": "person_kneeling:t2",
		"🧎🏼": "person_kneeling:t3",
		"🧎🏽": "person_kneeling:t4",
		"🧎🏾": "person_kneeling:t5",
		"🧎🏿": "person_kneeling:t6",
		"🧎‍♂️": "man_kneeling",
		"🧎🏻‍♂️": "man_kneeling:t2",
		"🧎🏼‍♂️": "man_kneeling:t3",
		"🧎🏽‍♂️": "man_kneeling:t4",
		"🧎🏾‍♂️": "man_kneeling:t5",
		"🧎🏿‍♂️": "man_kneeling:t6",
		"🧎‍♀️": "woman_kneeling",
		"🧎🏻‍♀️": "woman_kneeling:t2",
		"🧎🏼‍♀️": "woman_kneeling:t3",
		"🧎🏽‍♀️": "woman_kneeling:t4",
		"🧎🏾‍♀️": "woman_kneeling:t5",
		"🧎🏿‍♀️": "woman_kneeling:t6",
		"🧑‍🦯": "person_with_white_cane",
		"🧑🏻‍🦯": "person_with_white_cane:t2",
		"🧑🏼‍🦯": "person_with_white_cane:t3",
		"🧑🏽‍🦯": "person_with_white_cane:t4",
		"🧑🏾‍🦯": "person_with_white_cane:t5",
		"🧑🏿‍🦯": "person_with_white_cane:t6",
		"👨‍🦯": "man_with_white_cane",
		"👨🏻‍🦯": "man_with_white_cane:t2",
		"👨🏼‍🦯": "man_with_white_cane:t3",
		"👨🏽‍🦯": "man_with_white_cane:t4",
		"👨🏾‍🦯": "man_with_white_cane:t5",
		"👨🏿‍🦯": "man_with_white_cane:t6",
		"👩‍🦯": "woman_with_white_cane",
		"👩🏻‍🦯": "woman_with_white_cane:t2",
		"👩🏼‍🦯": "woman_with_white_cane:t3",
		"👩🏽‍🦯": "woman_with_white_cane:t4",
		"👩🏾‍🦯": "woman_with_white_cane:t5",
		"👩🏿‍🦯": "woman_with_white_cane:t6",
		"🧑‍🦼": "person_in_motorized_wheelchair",
		"🧑🏻‍🦼": "person_in_motorized_wheelchair:t2",
		"🧑🏼‍🦼": "person_in_motorized_wheelchair:t3",
		"🧑🏽‍🦼": "person_in_motorized_wheelchair:t4",
		"🧑🏾‍🦼": "person_in_motorized_wheelchair:t5",
		"🧑🏿‍🦼": "person_in_motorized_wheelchair:t6",
		"👨‍🦼": "man_in_motorized_wheelchair",
		"👨🏻‍🦼": "man_in_motorized_wheelchair:t2",
		"👨🏼‍🦼": "man_in_motorized_wheelchair:t3",
		"👨🏽‍🦼": "man_in_motorized_wheelchair:t4",
		"👨🏾‍🦼": "man_in_motorized_wheelchair:t5",
		"👨🏿‍🦼": "man_in_motorized_wheelchair:t6",
		"👩‍🦼": "woman_in_motorized_wheelchair",
		"👩🏻‍🦼": "woman_in_motorized_wheelchair:t2",
		"👩🏼‍🦼": "woman_in_motorized_wheelchair:t3",
		"👩🏽‍🦼": "woman_in_motorized_wheelchair:t4",
		"👩🏾‍🦼": "woman_in_motorized_wheelchair:t5",
		"👩🏿‍🦼": "woman_in_motorized_wheelchair:t6",
		"🧑‍🦽": "person_in_manual_wheelchair",
		"🧑🏻‍🦽": "person_in_manual_wheelchair:t2",
		"🧑🏼‍🦽": "person_in_manual_wheelchair:t3",
		"🧑🏽‍🦽": "person_in_manual_wheelchair:t4",
		"🧑🏾‍🦽": "person_in_manual_wheelchair:t5",
		"🧑🏿‍🦽": "person_in_manual_wheelchair:t6",
		"👨‍🦽": "man_in_manual_wheelchair",
		"👨🏻‍🦽": "man_in_manual_wheelchair:t2",
		"👨🏼‍🦽": "man_in_manual_wheelchair:t3",
		"👨🏽‍🦽": "man_in_manual_wheelchair:t4",
		"👨🏾‍🦽": "man_in_manual_wheelchair:t5",
		"👨🏿‍🦽": "man_in_manual_wheelchair:t6",
		"👩‍🦽": "woman_in_manual_wheelchair",
		"👩🏻‍🦽": "woman_in_manual_wheelchair:t2",
		"👩🏼‍🦽": "woman_in_manual_wheelchair:t3",
		"👩🏽‍🦽": "woman_in_manual_wheelchair:t4",
		"👩🏾‍🦽": "woman_in_manual_wheelchair:t5",
		"👩🏿‍🦽": "woman_in_manual_wheelchair:t6",
		"🏃": "person_running",
		"🏃🏻": "person_running:t2",
		"🏃🏼": "person_running:t3",
		"🏃🏽": "person_running:t4",
		"🏃🏾": "person_running:t5",
		"🏃🏿": "person_running:t6",
		"🏃‍♂️": "man_running",
		"🏃🏻‍♂️": "man_running:t2",
		"🏃🏼‍♂️": "man_running:t3",
		"🏃🏽‍♂️": "man_running:t4",
		"🏃🏾‍♂️": "man_running:t5",
		"🏃🏿‍♂️": "man_running:t6",
		"🏃‍♀️": "woman_running",
		"🏃🏻‍♀️": "woman_running:t2",
		"🏃🏼‍♀️": "woman_running:t3",
		"🏃🏽‍♀️": "woman_running:t4",
		"🏃🏾‍♀️": "woman_running:t5",
		"🏃🏿‍♀️": "woman_running:t6",
		"🧑‍🩰": "ballet_dancer",
		"🧑🏻‍🩰": "ballet_dancer:t2",
		"🧑🏼‍🩰": "ballet_dancer:t3",
		"🧑🏽‍🩰": "ballet_dancer:t4",
		"🧑🏾‍🩰": "ballet_dancer:t5",
		"🧑🏿‍🩰": "ballet_dancer:t6",
		"💃": "woman_dancing",
		"💃🏻": "woman_dancing:t2",
		"💃🏼": "woman_dancing:t3",
		"💃🏽": "woman_dancing:t4",
		"💃🏾": "woman_dancing:t5",
		"💃🏿": "woman_dancing:t6",
		"🕺": "man_dancing",
		"🕺🏻": "man_dancing:t2",
		"🕺🏼": "man_dancing:t3",
		"🕺🏽": "man_dancing:t4",
		"🕺🏾": "man_dancing:t5",
		"🕺🏿": "man_dancing:t6",
		"🕴": "person_in_suit_levitating",
		"🕴🏻": "person_in_suit_levitating:t2",
		"🕴🏼": "person_in_suit_levitating:t3",
		"🕴🏽": "person_in_suit_levitating:t4",
		"🕴🏾": "person_in_suit_levitating:t5",
		"🕴🏿": "person_in_suit_levitating:t6",
		"👯": "people_with_bunny_ears",
		"👯‍♂️": "men_with_bunny_ears",
		"👯‍♀️": "women_with_bunny_ears",
		"🧖": "person_in_steamy_room",
		"🧖🏻": "person_in_steamy_room:t2",
		"🧖🏼": "person_in_steamy_room:t3",
		"🧖🏽": "person_in_steamy_room:t4",
		"🧖🏾": "person_in_steamy_room:t5",
		"🧖🏿": "person_in_steamy_room:t6",
		"🧖‍♂️": "man_in_steamy_room",
		"🧖🏻‍♂️": "man_in_steamy_room:t2",
		"🧖🏼‍♂️": "man_in_steamy_room:t3",
		"🧖🏽‍♂️": "man_in_steamy_room:t4",
		"🧖🏾‍♂️": "man_in_steamy_room:t5",
		"🧖🏿‍♂️": "man_in_steamy_room:t6",
		"🧖‍♀️": "woman_in_steamy_room",
		"🧖🏻‍♀️": "woman_in_steamy_room:t2",
		"🧖🏼‍♀️": "woman_in_steamy_room:t3",
		"🧖🏽‍♀️": "woman_in_steamy_room:t4",
		"🧖🏾‍♀️": "woman_in_steamy_room:t5",
		"🧖🏿‍♀️": "woman_in_steamy_room:t6",
		"🧗": "person_climbing",
		"🧗🏻": "person_climbing:t2",
		"🧗🏼": "person_climbing:t3",
		"🧗🏽": "person_climbing:t4",
		"🧗🏾": "person_climbing:t5",
		"🧗🏿": "person_climbing:t6",
		"🧗‍♂️": "man_climbing",
		"🧗🏻‍♂️": "man_climbing:t2",
		"🧗🏼‍♂️": "man_climbing:t3",
		"🧗🏽‍♂️": "man_climbing:t4",
		"🧗🏾‍♂️": "man_climbing:t5",
		"🧗🏿‍♂️": "man_climbing:t6",
		"🧗‍♀️": "woman_climbing",
		"🧗🏻‍♀️": "woman_climbing:t2",
		"🧗🏼‍♀️": "woman_climbing:t3",
		"🧗🏽‍♀️": "woman_climbing:t4",
		"🧗🏾‍♀️": "woman_climbing:t5",
		"🧗🏿‍♀️": "woman_climbing:t6",
		"🤺": "person_fencing",
		"🏇": "horse_racing",
		"🏇🏻": "horse_racing:t2",
		"🏇🏼": "horse_racing:t3",
		"🏇🏽": "horse_racing:t4",
		"🏇🏾": "horse_racing:t5",
		"🏇🏿": "horse_racing:t6",
		"⛷": "skier",
		"🏂": "snowboarder",
		"🏂🏻": "snowboarder:t2",
		"🏂🏼": "snowboarder:t3",
		"🏂🏽": "snowboarder:t4",
		"🏂🏾": "snowboarder:t5",
		"🏂🏿": "snowboarder:t6",
		"🏌": "person_golfing",
		"🏌🏻": "person_golfing:t2",
		"🏌🏼": "person_golfing:t3",
		"🏌🏽": "person_golfing:t4",
		"🏌🏾": "person_golfing:t5",
		"🏌🏿": "person_golfing:t6",
		"🏌️‍♂️": "man_golfing",
		"🏌🏻‍♂️": "man_golfing:t2",
		"🏌🏼‍♂️": "man_golfing:t3",
		"🏌🏽‍♂️": "man_golfing:t4",
		"🏌🏾‍♂️": "man_golfing:t5",
		"🏌🏿‍♂️": "man_golfing:t6",
		"🏌️‍♀️": "woman_golfing",
		"🏌🏻‍♀️": "woman_golfing:t2",
		"🏌🏼‍♀️": "woman_golfing:t3",
		"🏌🏽‍♀️": "woman_golfing:t4",
		"🏌🏾‍♀️": "woman_golfing:t5",
		"🏌🏿‍♀️": "woman_golfing:t6",
		"🏄": "person_surfing",
		"🏄🏻": "person_surfing:t2",
		"🏄🏼": "person_surfing:t3",
		"🏄🏽": "person_surfing:t4",
		"🏄🏾": "person_surfing:t5",
		"🏄🏿": "person_surfing:t6",
		"🏄‍♂️": "man_surfing",
		"🏄🏻‍♂️": "man_surfing:t2",
		"🏄🏼‍♂️": "man_surfing:t3",
		"🏄🏽‍♂️": "man_surfing:t4",
		"🏄🏾‍♂️": "man_surfing:t5",
		"🏄🏿‍♂️": "man_surfing:t6",
		"🏄‍♀️": "woman_surfing",
		"🏄🏻‍♀️": "woman_surfing:t2",
		"🏄🏼‍♀️": "woman_surfing:t3",
		"🏄🏽‍♀️": "woman_surfing:t4",
		"🏄🏾‍♀️": "woman_surfing:t5",
		"🏄🏿‍♀️": "woman_surfing:t6",
		"🚣": "person_rowing_boat",
		"🚣🏻": "person_rowing_boat:t2",
		"🚣🏼": "person_rowing_boat:t3",
		"🚣🏽": "person_rowing_boat:t4",
		"🚣🏾": "person_rowing_boat:t5",
		"🚣🏿": "person_rowing_boat:t6",
		"🚣‍♂️": "man_rowing_boat",
		"🚣🏻‍♂️": "man_rowing_boat:t2",
		"🚣🏼‍♂️": "man_rowing_boat:t3",
		"🚣🏽‍♂️": "man_rowing_boat:t4",
		"🚣🏾‍♂️": "man_rowing_boat:t5",
		"🚣🏿‍♂️": "man_rowing_boat:t6",
		"🚣‍♀️": "woman_rowing_boat",
		"🚣🏻‍♀️": "woman_rowing_boat:t2",
		"🚣🏼‍♀️": "woman_rowing_boat:t3",
		"🚣🏽‍♀️": "woman_rowing_boat:t4",
		"🚣🏾‍♀️": "woman_rowing_boat:t5",
		"🚣🏿‍♀️": "woman_rowing_boat:t6",
		"🏊": "person_swimming",
		"🏊🏻": "person_swimming:t2",
		"🏊🏼": "person_swimming:t3",
		"🏊🏽": "person_swimming:t4",
		"🏊🏾": "person_swimming:t5",
		"🏊🏿": "person_swimming:t6",
		"🏊‍♂️": "man_swimming",
		"🏊🏻‍♂️": "man_swimming:t2",
		"🏊🏼‍♂️": "man_swimming:t3",
		"🏊🏽‍♂️": "man_swimming:t4",
		"🏊🏾‍♂️": "man_swimming:t5",
		"🏊🏿‍♂️": "man_swimming:t6",
		"🏊‍♀️": "woman_swimming",
		"🏊🏻‍♀️": "woman_swimming:t2",
		"🏊🏼‍♀️": "woman_swimming:t3",
		"🏊🏽‍♀️": "woman_swimming:t4",
		"🏊🏾‍♀️": "woman_swimming:t5",
		"🏊🏿‍♀️": "woman_swimming:t6",
		"⛹": "person_bouncing_ball",
		"⛹🏻": "person_bouncing_ball:t2",
		"⛹🏼": "person_bouncing_ball:t3",
		"⛹🏽": "person_bouncing_ball:t4",
		"⛹🏾": "person_bouncing_ball:t5",
		"⛹🏿": "person_bouncing_ball:t6",
		"⛹️‍♂️": "man_bouncing_ball",
		"⛹🏻‍♂️": "man_bouncing_ball:t2",
		"⛹🏼‍♂️": "man_bouncing_ball:t3",
		"⛹🏽‍♂️": "man_bouncing_ball:t4",
		"⛹🏾‍♂️": "man_bouncing_ball:t5",
		"⛹🏿‍♂️": "man_bouncing_ball:t6",
		"⛹️‍♀️": "woman_bouncing_ball",
		"⛹🏻‍♀️": "woman_bouncing_ball:t2",
		"⛹🏼‍♀️": "woman_bouncing_ball:t3",
		"⛹🏽‍♀️": "woman_bouncing_ball:t4",
		"⛹🏾‍♀️": "woman_bouncing_ball:t5",
		"⛹🏿‍♀️": "woman_bouncing_ball:t6",
		"🏋": "person_lifting_weights",
		"🏋🏻": "person_lifting_weights:t2",
		"🏋🏼": "person_lifting_weights:t3",
		"🏋🏽": "person_lifting_weights:t4",
		"🏋🏾": "person_lifting_weights:t5",
		"🏋🏿": "person_lifting_weights:t6",
		"🏋️‍♂️": "man_lifting_weights",
		"🏋🏻‍♂️": "man_lifting_weights:t2",
		"🏋🏼‍♂️": "man_lifting_weights:t3",
		"🏋🏽‍♂️": "man_lifting_weights:t4",
		"🏋🏾‍♂️": "man_lifting_weights:t5",
		"🏋🏿‍♂️": "man_lifting_weights:t6",
		"🏋️‍♀️": "woman_lifting_weights",
		"🏋🏻‍♀️": "woman_lifting_weights:t2",
		"🏋🏼‍♀️": "woman_lifting_weights:t3",
		"🏋🏽‍♀️": "woman_lifting_weights:t4",
		"🏋🏾‍♀️": "woman_lifting_weights:t5",
		"🏋🏿‍♀️": "woman_lifting_weights:t6",
		"🚴": "person_biking",
		"🚴🏻": "person_biking:t2",
		"🚴🏼": "person_biking:t3",
		"🚴🏽": "person_biking:t4",
		"🚴🏾": "person_biking:t5",
		"🚴🏿": "person_biking:t6",
		"🚴‍♂️": "man_biking",
		"🚴🏻‍♂️": "man_biking:t2",
		"🚴🏼‍♂️": "man_biking:t3",
		"🚴🏽‍♂️": "man_biking:t4",
		"🚴🏾‍♂️": "man_biking:t5",
		"🚴🏿‍♂️": "man_biking:t6",
		"🚴‍♀️": "woman_biking",
		"🚴🏻‍♀️": "woman_biking:t2",
		"🚴🏼‍♀️": "woman_biking:t3",
		"🚴🏽‍♀️": "woman_biking:t4",
		"🚴🏾‍♀️": "woman_biking:t5",
		"🚴🏿‍♀️": "woman_biking:t6",
		"🚵": "person_mountain_biking",
		"🚵🏻": "person_mountain_biking:t2",
		"🚵🏼": "person_mountain_biking:t3",
		"🚵🏽": "person_mountain_biking:t4",
		"🚵🏾": "person_mountain_biking:t5",
		"🚵🏿": "person_mountain_biking:t6",
		"🚵‍♂️": "man_mountain_biking",
		"🚵🏻‍♂️": "man_mountain_biking:t2",
		"🚵🏼‍♂️": "man_mountain_biking:t3",
		"🚵🏽‍♂️": "man_mountain_biking:t4",
		"🚵🏾‍♂️": "man_mountain_biking:t5",
		"🚵🏿‍♂️": "man_mountain_biking:t6",
		"🚵‍♀️": "woman_mountain_biking",
		"🚵🏻‍♀️": "woman_mountain_biking:t2",
		"🚵🏼‍♀️": "woman_mountain_biking:t3",
		"🚵🏽‍♀️": "woman_mountain_biking:t4",
		"🚵🏾‍♀️": "woman_mountain_biking:t5",
		"🚵🏿‍♀️": "woman_mountain_biking:t6",
		"🤸": "person_cartwheeling",
		"🤸🏻": "person_cartwheeling:t2",
		"🤸🏼": "person_cartwheeling:t3",
		"🤸🏽": "person_cartwheeling:t4",
		"🤸🏾": "person_cartwheeling:t5",
		"🤸🏿": "person_cartwheeling:t6",
		"🤸‍♂️": "man_cartwheeling",
		"🤸🏻‍♂️": "man_cartwheeling:t2",
		"🤸🏼‍♂️": "man_cartwheeling:t3",
		"🤸🏽‍♂️": "man_cartwheeling:t4",
		"🤸🏾‍♂️": "man_cartwheeling:t5",
		"🤸🏿‍♂️": "man_cartwheeling:t6",
		"🤸‍♀️": "woman_cartwheeling",
		"🤸🏻‍♀️": "woman_cartwheeling:t2",
		"🤸🏼‍♀️": "woman_cartwheeling:t3",
		"🤸🏽‍♀️": "woman_cartwheeling:t4",
		"🤸🏾‍♀️": "woman_cartwheeling:t5",
		"🤸🏿‍♀️": "woman_cartwheeling:t6",
		"🤼": "people_wrestling",
		"🤼‍♂️": "men_wrestling",
		"🤼‍♀️": "women_wrestling",
		"🤽": "person_playing_water_polo",
		"🤽🏻": "person_playing_water_polo:t2",
		"🤽🏼": "person_playing_water_polo:t3",
		"🤽🏽": "person_playing_water_polo:t4",
		"🤽🏾": "person_playing_water_polo:t5",
		"🤽🏿": "person_playing_water_polo:t6",
		"🤽‍♂️": "man_playing_water_polo",
		"🤽🏻‍♂️": "man_playing_water_polo:t2",
		"🤽🏼‍♂️": "man_playing_water_polo:t3",
		"🤽🏽‍♂️": "man_playing_water_polo:t4",
		"🤽🏾‍♂️": "man_playing_water_polo:t5",
		"🤽🏿‍♂️": "man_playing_water_polo:t6",
		"🤽‍♀️": "woman_playing_water_polo",
		"🤽🏻‍♀️": "woman_playing_water_polo:t2",
		"🤽🏼‍♀️": "woman_playing_water_polo:t3",
		"🤽🏽‍♀️": "woman_playing_water_polo:t4",
		"🤽🏾‍♀️": "woman_playing_water_polo:t5",
		"🤽🏿‍♀️": "woman_playing_water_polo:t6",
		"🤾": "person_playing_handball",
		"🤾🏻": "person_playing_handball:t2",
		"🤾🏼": "person_playing_handball:t3",
		"🤾🏽": "person_playing_handball:t4",
		"🤾🏾": "person_playing_handball:t5",
		"🤾🏿": "person_playing_handball:t6",
		"🤾‍♂️": "man_playing_handball",
		"🤾🏻‍♂️": "man_playing_handball:t2",
		"🤾🏼‍♂️": "man_playing_handball:t3",
		"🤾🏽‍♂️": "man_playing_handball:t4",
		"🤾🏾‍♂️": "man_playing_handball:t5",
		"🤾🏿‍♂️": "man_playing_handball:t6",
		"🤾‍♀️": "woman_playing_handball",
		"🤾🏻‍♀️": "woman_playing_handball:t2",
		"🤾🏼‍♀️": "woman_playing_handball:t3",
		"🤾🏽‍♀️": "woman_playing_handball:t4",
		"🤾🏾‍♀️": "woman_playing_handball:t5",
		"🤾🏿‍♀️": "woman_playing_handball:t6",
		"🤹": "person_juggling",
		"🤹🏻": "person_juggling:t2",
		"🤹🏼": "person_juggling:t3",
		"🤹🏽": "person_juggling:t4",
		"🤹🏾": "person_juggling:t5",
		"🤹🏿": "person_juggling:t6",
		"🤹‍♂️": "man_juggling",
		"🤹🏻‍♂️": "man_juggling:t2",
		"🤹🏼‍♂️": "man_juggling:t3",
		"🤹🏽‍♂️": "man_juggling:t4",
		"🤹🏾‍♂️": "man_juggling:t5",
		"🤹🏿‍♂️": "man_juggling:t6",
		"🤹‍♀️": "woman_juggling",
		"🤹🏻‍♀️": "woman_juggling:t2",
		"🤹🏼‍♀️": "woman_juggling:t3",
		"🤹🏽‍♀️": "woman_juggling:t4",
		"🤹🏾‍♀️": "woman_juggling:t5",
		"🤹🏿‍♀️": "woman_juggling:t6",
		"🧘": "person_in_lotus_position",
		"🧘🏻": "person_in_lotus_position:t2",
		"🧘🏼": "person_in_lotus_position:t3",
		"🧘🏽": "person_in_lotus_position:t4",
		"🧘🏾": "person_in_lotus_position:t5",
		"🧘🏿": "person_in_lotus_position:t6",
		"🧘‍♂️": "man_in_lotus_position",
		"🧘🏻‍♂️": "man_in_lotus_position:t2",
		"🧘🏼‍♂️": "man_in_lotus_position:t3",
		"🧘🏽‍♂️": "man_in_lotus_position:t4",
		"🧘🏾‍♂️": "man_in_lotus_position:t5",
		"🧘🏿‍♂️": "man_in_lotus_position:t6",
		"🧘‍♀️": "woman_in_lotus_position",
		"🧘🏻‍♀️": "woman_in_lotus_position:t2",
		"🧘🏼‍♀️": "woman_in_lotus_position:t3",
		"🧘🏽‍♀️": "woman_in_lotus_position:t4",
		"🧘🏾‍♀️": "woman_in_lotus_position:t5",
		"🧘🏿‍♀️": "woman_in_lotus_position:t6",
		"🛀": "person_taking_bath",
		"🛀🏻": "person_taking_bath:t2",
		"🛀🏼": "person_taking_bath:t3",
		"🛀🏽": "person_taking_bath:t4",
		"🛀🏾": "person_taking_bath:t5",
		"🛀🏿": "person_taking_bath:t6",
		"🛌": "person_in_bed",
		"🛌🏻": "person_in_bed:t2",
		"🛌🏼": "person_in_bed:t3",
		"🛌🏽": "person_in_bed:t4",
		"🛌🏾": "person_in_bed:t5",
		"🛌🏿": "person_in_bed:t6",
		"🧑‍🤝‍🧑": "people_holding_hands",
		"👭": "women_holding_hands",
		"👭🏻": "women_holding_hands:t2",
		"👭🏼": "women_holding_hands:t3",
		"👭🏽": "women_holding_hands:t4",
		"👭🏾": "women_holding_hands:t5",
		"👭🏿": "women_holding_hands:t6",
		"👫": "woman_and_man_holding_hands",
		"👫🏻": "woman_and_man_holding_hands:t2",
		"👫🏼": "woman_and_man_holding_hands:t3",
		"👫🏽": "woman_and_man_holding_hands:t4",
		"👫🏾": "woman_and_man_holding_hands:t5",
		"👫🏿": "woman_and_man_holding_hands:t6",
		"👬": "men_holding_hands",
		"👬🏻": "men_holding_hands:t2",
		"👬🏼": "men_holding_hands:t3",
		"👬🏽": "men_holding_hands:t4",
		"👬🏾": "men_holding_hands:t5",
		"👬🏿": "men_holding_hands:t6",
		"💏": "kiss",
		"💏🏻": "kiss:t2",
		"💏🏼": "kiss:t3",
		"💏🏽": "kiss:t4",
		"💏🏾": "kiss:t5",
		"💏🏿": "kiss:t6",
		"👩‍❤️‍💋‍👨": "kiss_woman_man",
		"👩🏻‍❤️‍💋‍👨": "kiss_woman_man:t2",
		"👩🏼‍❤️‍💋‍👨": "kiss_woman_man:t3",
		"👩🏽‍❤️‍💋‍👨": "kiss_woman_man:t4",
		"👩🏾‍❤️‍💋‍👨": "kiss_woman_man:t5",
		"👩🏿‍❤️‍💋‍👨": "kiss_woman_man:t6",
		"👨‍❤️‍💋‍👨": "kiss_man_man",
		"👨🏻‍❤️‍💋‍👨": "kiss_man_man:t2",
		"👨🏼‍❤️‍💋‍👨": "kiss_man_man:t3",
		"👨🏽‍❤️‍💋‍👨": "kiss_man_man:t4",
		"👨🏾‍❤️‍💋‍👨": "kiss_man_man:t5",
		"👨🏿‍❤️‍💋‍👨": "kiss_man_man:t6",
		"👩‍❤️‍💋‍👩": "kiss_woman_woman",
		"👩🏻‍❤️‍💋‍👩": "kiss_woman_woman:t2",
		"👩🏼‍❤️‍💋‍👩": "kiss_woman_woman:t3",
		"👩🏽‍❤️‍💋‍👩": "kiss_woman_woman:t4",
		"👩🏾‍❤️‍💋‍👩": "kiss_woman_woman:t5",
		"👩🏿‍❤️‍💋‍👩": "kiss_woman_woman:t6",
		"💑": "couple_with_heart",
		"💑🏻": "couple_with_heart:t2",
		"💑🏼": "couple_with_heart:t3",
		"💑🏽": "couple_with_heart:t4",
		"💑🏾": "couple_with_heart:t5",
		"💑🏿": "couple_with_heart:t6",
		"👩‍❤️‍👨": "couple_with_heart",
		"👩🏻‍❤️‍👨": "couple_with_heart:t2",
		"👩🏼‍❤️‍👨": "couple_with_heart:t3",
		"👩🏽‍❤️‍👨": "couple_with_heart:t4",
		"👩🏾‍❤️‍👨": "couple_with_heart:t5",
		"👩🏿‍❤️‍👨": "couple_with_heart:t6",
		"👨‍❤️‍👨": "couple_with_heart_man_man",
		"👨🏻‍❤️‍👨": "couple_with_heart_man_man:t2",
		"👨🏼‍❤️‍👨": "couple_with_heart_man_man:t3",
		"👨🏽‍❤️‍👨": "couple_with_heart_man_man:t4",
		"👨🏾‍❤️‍👨": "couple_with_heart_man_man:t5",
		"👨🏿‍❤️‍👨": "couple_with_heart_man_man:t6",
		"👩‍❤️‍👩": "couple_with_heart_woman_woman",
		"👩🏻‍❤️‍👩": "couple_with_heart_woman_woman:t2",
		"👩🏼‍❤️‍👩": "couple_with_heart_woman_woman:t3",
		"👩🏽‍❤️‍👩": "couple_with_heart_woman_woman:t4",
		"👩🏾‍❤️‍👩": "couple_with_heart_woman_woman:t5",
		"👩🏿‍❤️‍👩": "couple_with_heart_woman_woman:t6",
		"👨‍👩‍👦": "family_man_woman_boy",
		"👨‍👩‍👧": "family_man_woman_girl",
		"👨‍👩‍👧‍👦": "family_man_woman_girl_boy",
		"👨‍👩‍👦‍👦": "family_man_woman_boy_boy",
		"👨‍👩‍👧‍👧": "family_man_woman_girl_girl",
		"👨‍👨‍👦": "family_man_man_boy",
		"👨‍👨‍👧": "family_man_man_girl",
		"👨‍👨‍👧‍👦": "family_man_man_girl_boy",
		"👨‍👨‍👦‍👦": "family_man_man_boy_boy",
		"👨‍👨‍👧‍👧": "family_man_man_girl_girl",
		"👩‍👩‍👦": "family_woman_woman_boy",
		"👩‍👩‍👧": "family_woman_woman_girl",
		"👩‍👩‍👧‍👦": "family_woman_woman_girl_boy",
		"👩‍👩‍👦‍👦": "family_woman_woman_boy_boy",
		"👩‍👩‍👧‍👧": "family_woman_woman_girl_girl",
		"👨‍👦": "family_man_boy",
		"👨‍👦‍👦": "family_man_boy_boy",
		"👨‍👧": "family_man_girl",
		"👨‍👧‍👦": "family_man_girl_boy",
		"👨‍👧‍👧": "family_man_girl_girl",
		"👩‍👦": "family_woman_boy",
		"👩‍👦‍👦": "family_woman_boy_boy",
		"👩‍👧": "family_woman_girl",
		"👩‍👧‍👦": "family_woman_girl_boy",
		"👩‍👧‍👧": "family_woman_girl_girl",
		"🗣": "speaking_head",
		"👤": "bust_in_silhouette",
		"👥": "busts_in_silhouette",
		"🫂": "people_hugging",
		"👪": "family",
		"🧑‍🧑‍🧒": "family_adult_adult_child",
		"🧑‍🧑‍🧒‍🧒": "family_adult_adult_child_child",
		"🧑‍🧒": "family_adult_child",
		"🧑‍🧒‍🧒": "family_adult_child_child",
		"👣": "footprints",
		"🫆": "fingerprint",
		"🐵": "monkey_face",
		"🐒": "monkey",
		"🦍": "gorilla",
		"🦧": "orangutan",
		"🐶": "dog_face",
		"🐕": "dog",
		"🦮": "guide_dog",
		"🐕‍🦺": "service_dog",
		"🐩": "poodle",
		"🐺": "wolf",
		"🦊": "fox",
		"🦝": "raccoon",
		"🐱": "cat_face",
		"🐈": "cat",
		"🐈‍⬛": "black_cat",
		"🦁": "lion",
		"🐯": "tiger_face",
		"🐅": "tiger",
		"🐆": "leopard",
		"🐴": "horse_face",
		"🫎": "moose",
		"🫏": "donkey",
		"🐎": "horse",
		"🦄": "unicorn",
		"🦓": "zebra",
		"🦌": "deer",
		"🦬": "bison",
		"🐮": "cow_face",
		"🐂": "ox",
		"🐃": "water_buffalo",
		"🐄": "cow",
		"🐷": "pig_face",
		"🐖": "pig",
		"🐗": "boar",
		"🐽": "pig_nose",
		"🐏": "ram",
		"🐑": "ewe",
		"🐐": "goat",
		"🐪": "camel",
		"🐫": "two_hump_camel",
		"🦙": "llama",
		"🦒": "giraffe",
		"🐘": "elephant",
		"🦣": "mammoth",
		"🦏": "rhinoceros",
		"🦛": "hippopotamus",
		"🐭": "mouse_face",
		"🐁": "mouse",
		"🐀": "rat",
		"🐹": "hamster",
		"🐰": "rabbit_face",
		"🐇": "rabbit",
		"🐿": "chipmunk",
		"🦫": "beaver",
		"🦔": "hedgehog",
		"🦇": "bat",
		"🐻": "bear",
		"🐻‍❄️": "polar_bear",
		"🐨": "koala",
		"🐼": "panda",
		"🦥": "sloth",
		"🦦": "otter",
		"🦨": "skunk",
		"🦘": "kangaroo",
		"🦡": "badger",
		"🐾": "paw_prints",
		"🦃": "turkey",
		"🐔": "chicken",
		"🐓": "rooster",
		"🐣": "hatching_chick",
		"🐤": "baby_chick",
		"🐥": "front_facing_baby_chick",
		"🐦": "bird",
		"🐧": "penguin",
		"🕊": "dove",
		"🦅": "eagle",
		"🦆": "duck",
		"🦢": "swan",
		"🦉": "owl",
		"🦤": "dodo",
		"🪶": "feather",
		"🦩": "flamingo",
		"🦚": "peacock",
		"🦜": "parrot",
		"🪽": "wing",
		"🐦‍⬛": "black_bird",
		"🪿": "goose",
		"🐦‍🔥": "phoenix",
		"🐸": "frog",
		"🐊": "crocodile",
		"🐢": "turtle",
		"🦎": "lizard",
		"🐍": "snake",
		"🐲": "dragon_face",
		"🐉": "dragon",
		"🦕": "sauropod",
		"🦖": "t_rex",
		"🐳": "spouting_whale",
		"🐋": "whale",
		"🐬": "dolphin",
		"🫍": "orca",
		"🦭": "seal",
		"🐟": "fish",
		"🐠": "tropical_fish",
		"🐡": "blowfish",
		"🦈": "shark",
		"🐙": "octopus",
		"🐚": "spiral_shell",
		"🪸": "coral",
		"🪼": "jellyfish",
		"🦀": "crab",
		"🦞": "lobster",
		"🦐": "shrimp",
		"🦑": "squid",
		"🦪": "oyster",
		"🐌": "snail",
		"🦋": "butterfly",
		"🐛": "bug",
		"🐜": "ant",
		"🐝": "honeybee",
		"🪲": "beetle",
		"🐞": "lady_beetle",
		"🦗": "cricket",
		"🪳": "cockroach",
		"🕷": "spider",
		"🕸": "spider_web",
		"🦂": "scorpion",
		"🦟": "mosquito",
		"🪰": "fly",
		"🪱": "worm",
		"🦠": "microbe",
		"💐": "bouquet",
		"🌸": "cherry_blossom",
		"💮": "white_flower",
		"🪷": "lotus",
		"🏵": "rosette",
		"🌹": "rose",
		"🥀": "wilted_flower",
		"🌺": "hibiscus",
		"🌻": "sunflower",
		"🌼": "blossom",
		"🌷": "tulip",
		"🪻": "hyacinth",
		"🌱": "seedling",
		"🪴": "potted_plant",
		"🌲": "evergreen_tree",
		"🌳": "deciduous_tree",
		"🌴": "palm_tree",
		"🌵": "cactus",
		"🌾": "sheaf_of_rice",
		"🌿": "herb",
		"☘": "shamrock",
		"🍀": "four_leaf_clover",
		"🍁": "maple_leaf",
		"🍂": "fallen_leaf",
		"🍃": "leaf_fluttering_in_wind",
		"🪹": "empty_nest",
		"🪺": "nest_with_eggs",
		"🍄": "mushroom",
		"🪾": "leafless_tree",
		"🍇": "grapes",
		"🍈": "melon",
		"🍉": "watermelon",
		"🍊": "tangerine",
		"🍋": "lemon",
		"🍋‍🟩": "lime",
		"🍌": "banana",
		"🍍": "pineapple",
		"🥭": "mango",
		"🍎": "red_apple",
		"🍏": "green_apple",
		"🍐": "pear",
		"🍑": "peach",
		"🍒": "cherries",
		"🍓": "strawberry",
		"🫐": "blueberries",
		"🥝": "kiwi_fruit",
		"🍅": "tomato",
		"🫒": "olive",
		"🥥": "coconut",
		"🥑": "avocado",
		"🍆": "eggplant",
		"🥔": "potato",
		"🥕": "carrot",
		"🌽": "ear_of_corn",
		"🌶": "hot_pepper",
		"🫑": "bell_pepper",
		"🥒": "cucumber",
		"🥬": "leafy_green",
		"🥦": "broccoli",
		"🧄": "garlic",
		"🧅": "onion",
		"🥜": "peanuts",
		"🫘": "beans",
		"🌰": "chestnut",
		"🫚": "ginger_root",
		"🫛": "pea_pod",
		"🍄‍🟫": "brown_mushroom",
		"🫜": "root_vegetable",
		"🍞": "bread",
		"🥐": "croissant",
		"🥖": "baguette_bread",
		"🫓": "flatbread",
		"🥨": "pretzel",
		"🥯": "bagel",
		"🥞": "pancakes",
		"🧇": "waffle",
		"🧀": "cheese_wedge",
		"🍖": "meat_on_bone",
		"🍗": "poultry_leg",
		"🥩": "cut_of_meat",
		"🥓": "bacon",
		"🍔": "hamburger",
		"🍟": "french_fries",
		"🍕": "pizza",
		"🌭": "hot_dog",
		"🥪": "sandwich",
		"🌮": "taco",
		"🌯": "burrito",
		"🫔": "tamale",
		"🥙": "stuffed_flatbread",
		"🧆": "falafel",
		"🥚": "egg",
		"🍳": "cooking",
		"🥘": "shallow_pan_of_food",
		"🍲": "pot_of_food",
		"🫕": "fondue",
		"🥣": "bowl_with_spoon",
		"🥗": "green_salad",
		"🍿": "popcorn",
		"🧈": "butter",
		"🧂": "salt",
		"🥫": "canned_food",
		"🍱": "bento_box",
		"🍘": "rice_cracker",
		"🍙": "rice_ball",
		"🍚": "cooked_rice",
		"🍛": "curry_rice",
		"🍜": "steaming_bowl",
		"🍝": "spaghetti",
		"🍠": "roasted_sweet_potato",
		"🍢": "oden",
		"🍣": "sushi",
		"🍤": "fried_shrimp",
		"🍥": "fish_cake_with_swirl",
		"🥮": "moon_cake",
		"🍡": "dango",
		"🥟": "dumpling",
		"🥠": "fortune_cookie",
		"🥡": "takeout_box",
		"🍦": "soft_ice_cream",
		"🍧": "shaved_ice",
		"🍨": "ice_cream",
		"🍩": "doughnut",
		"🍪": "cookie",
		"🎂": "birthday_cake",
		"🍰": "shortcake",
		"🧁": "cupcake",
		"🥧": "pie",
		"🍫": "chocolate_bar",
		"🍬": "candy",
		"🍭": "lollipop",
		"🍮": "custard",
		"🍯": "honey_pot",
		"🍼": "baby_bottle",
		"🥛": "glass_of_milk",
		"☕": "hot_beverage",
		"🫖": "teapot",
		"🍵": "teacup_without_handle",
		"🍶": "sake",
		"🍾": "bottle_with_popping_cork",
		"🍷": "wine_glass",
		"🍸": "cocktail_glass",
		"🍹": "tropical_drink",
		"🍺": "beer_mug",
		"🍻": "clinking_beer_mugs",
		"🥂": "clinking_glasses",
		"🥃": "tumbler_glass",
		"🫗": "pouring_liquid",
		"🥤": "cup_with_straw",
		"🧋": "bubble_tea",
		"🧃": "beverage_box",
		"🧉": "mate",
		"🧊": "ice",
		"🥢": "chopsticks",
		"🍽": "fork_and_knife_with_plate",
		"🍴": "fork_and_knife",
		"🥄": "spoon",
		"🔪": "kitchen_knife",
		"🫙": "jar",
		"🏺": "amphora",
		"🌍": "globe_showing_europe_africa",
		"🌎": "globe_showing_americas",
		"🌏": "globe_showing_asia_australia",
		"🌐": "globe_with_meridians",
		"🗺": "world_map",
		"🗾": "map_of_japan",
		"🧭": "compass",
		"🏔": "snow_capped_mountain",
		"⛰": "mountain",
		"🛘": "landslide",
		"🌋": "volcano",
		"🗻": "mount_fuji",
		"🏕": "camping",
		"🏖": "beach_with_umbrella",
		"🏜": "desert",
		"🏝": "desert_island",
		"🏞": "national_park",
		"🏟": "stadium",
		"🏛": "classical_building",
		"🏗": "building_construction",
		"🧱": "brick",
		"🪨": "rock",
		"🪵": "wood",
		"🛖": "hut",
		"🏘": "houses",
		"🏚": "derelict_house",
		"🏠": "house",
		"🏡": "house_with_garden",
		"🏢": "office_building",
		"🏣": "japanese_post_office",
		"🏤": "post_office",
		"🏥": "hospital",
		"🏦": "bank",
		"🏨": "hotel",
		"🏩": "love_hotel",
		"🏪": "convenience_store",
		"🏫": "school",
		"🏬": "department_store",
		"🏭": "factory",
		"🏯": "japanese_castle",
		"🏰": "castle",
		"💒": "wedding",
		"🗼": "tokyo_tower",
		"🗽": "statue_of_liberty",
		"⛪": "church",
		"🕌": "mosque",
		"🛕": "hindu_temple",
		"🕍": "synagogue",
		"⛩": "shinto_shrine",
		"🕋": "kaaba",
		"⛲": "fountain",
		"⛺": "tent",
		"🌁": "foggy",
		"🌃": "night_with_stars",
		"🏙": "cityscape",
		"🌄": "sunrise_over_mountains",
		"🌅": "sunrise",
		"🌆": "cityscape_at_dusk",
		"🌇": "sunset",
		"🌉": "bridge_at_night",
		"♨": "hot_springs",
		"🎠": "carousel_horse",
		"🛝": "playground_slide",
		"🎡": "ferris_wheel",
		"🎢": "roller_coaster",
		"💈": "barber_pole",
		"🎪": "circus_tent",
		"🚂": "locomotive",
		"🚃": "railway_car",
		"🚄": "high_speed_train",
		"🚅": "bullet_train",
		"🚆": "train",
		"🚇": "metro",
		"🚈": "light_rail",
		"🚉": "station",
		"🚊": "tram",
		"🚝": "monorail",
		"🚞": "mountain_railway",
		"🚋": "tram_car",
		"🚌": "bus",
		"🚍": "oncoming_bus",
		"🚎": "trolleybus",
		"🚐": "minibus",
		"🚑": "ambulance",
		"🚒": "fire_engine",
		"🚓": "police_car",
		"🚔": "oncoming_police_car",
		"🚕": "taxi",
		"🚖": "oncoming_taxi",
		"🚗": "automobile",
		"🚘": "oncoming_automobile",
		"🚙": "sport_utility_vehicle",
		"🛻": "pickup_truck",
		"🚚": "delivery_truck",
		"🚛": "articulated_lorry",
		"🚜": "tractor",
		"🏎": "racing_car",
		"🏍": "motorcycle",
		"🛵": "motor_scooter",
		"🦽": "manual_wheelchair",
		"🦼": "motorized_wheelchair",
		"🛺": "auto_rickshaw",
		"🚲": "bicycle",
		"🛴": "kick_scooter",
		"🛹": "skateboard",
		"🛼": "roller_skate",
		"🚏": "bus_stop",
		"🛣": "motorway",
		"🛤": "railway_track",
		"🛢": "oil_drum",
		"⛽": "fuel_pump",
		"🛞": "wheel",
		"🚨": "police_car_light",
		"🚥": "horizontal_traffic_light",
		"🚦": "vertical_traffic_light",
		"🛑": "stop_sign",
		"🚧": "construction",
		"⚓": "anchor",
		"🛟": "ring_buoy",
		"⛵": "sailboat",
		"🛶": "canoe",
		"🚤": "speedboat",
		"🛳": "passenger_ship",
		"⛴": "ferry",
		"🛥": "motor_boat",
		"🚢": "ship",
		"✈": "airplane",
		"🛩": "small_airplane",
		"🛫": "airplane_departure",
		"🛬": "airplane_arrival",
		"🪂": "parachute",
		"💺": "seat",
		"🚁": "helicopter",
		"🚟": "suspension_railway",
		"🚠": "mountain_cableway",
		"🚡": "aerial_tramway",
		"🛰": "satellite",
		"🚀": "rocket",
		"🛸": "flying_saucer",
		"🛎": "bellhop_bell",
		"🧳": "luggage",
		"⌛": "hourglass_done",
		"⏳": "hourglass_not_done",
		"⌚": "watch",
		"⏰": "alarm_clock",
		"⏱": "stopwatch",
		"⏲": "timer_clock",
		"🕰": "mantelpiece_clock",
		"🕛": "twelve_o_clock",
		"🕧": "twelve_thirty",
		"🕐": "one_o_clock",
		"🕜": "one_thirty",
		"🕑": "two_o_clock",
		"🕝": "two_thirty",
		"🕒": "three_o_clock",
		"🕞": "three_thirty",
		"🕓": "four_o_clock",
		"🕟": "four_thirty",
		"🕔": "five_o_clock",
		"🕠": "five_thirty",
		"🕕": "six_o_clock",
		"🕡": "six_thirty",
		"🕖": "seven_o_clock",
		"🕢": "seven_thirty",
		"🕗": "eight_o_clock",
		"🕣": "eight_thirty",
		"🕘": "nine_o_clock",
		"🕤": "nine_thirty",
		"🕙": "ten_o_clock",
		"🕥": "ten_thirty",
		"🕚": "eleven_o_clock",
		"🕦": "eleven_thirty",
		"🌑": "new_moon",
		"🌒": "waxing_crescent_moon",
		"🌓": "first_quarter_moon",
		"🌔": "waxing_gibbous_moon",
		"🌕": "full_moon",
		"🌖": "waning_gibbous_moon",
		"🌗": "last_quarter_moon",
		"🌘": "waning_crescent_moon",
		"🌙": "crescent_moon",
		"🌚": "new_moon_face",
		"🌛": "first_quarter_moon_face",
		"🌜": "last_quarter_moon_face",
		"🌡": "thermometer",
		"☀": "sun",
		"🌝": "full_moon_face",
		"🌞": "sun_with_face",
		"🪐": "ringed_planet",
		"⭐": "star",
		"🌟": "glowing_star",
		"🌠": "shooting_star",
		"🌌": "milky_way",
		"☁": "cloud",
		"⛅": "sun_behind_cloud",
		"⛈": "cloud_with_lightning_and_rain",
		"🌤": "sun_behind_small_cloud",
		"🌥": "sun_behind_large_cloud",
		"🌦": "sun_behind_rain_cloud",
		"🌧": "cloud_with_rain",
		"🌨": "cloud_with_snow",
		"🌩": "cloud_with_lightning",
		"🌪": "tornado",
		"🌫": "fog",
		"🌬": "wind_face",
		"🌀": "cyclone",
		"🌈": "rainbow",
		"🌂": "closed_umbrella",
		"☂": "umbrella",
		"☔": "umbrella_with_rain_drops",
		"⛱": "umbrella_on_ground",
		"⚡": "high_voltage",
		"❄": "snowflake",
		"☃": "snowman",
		"⛄": "snowman_without_snow",
		"☄": "comet",
		"🔥": "fire",
		"💧": "droplet",
		"🌊": "ocean",
		"🎃": "jack_o_lantern",
		"🎄": "christmas_tree",
		"🎆": "fireworks",
		"🎇": "sparkler",
		"🧨": "firecracker",
		"✨": "sparkles",
		"🎈": "balloon",
		"🎉": "tada",
		"🎊": "confetti_ball",
		"🎋": "tanabata_tree",
		"🎍": "pine_decoration",
		"🎎": "japanese_dolls",
		"🎏": "carp_streamer",
		"🎐": "wind_chime",
		"🎑": "moon_viewing_ceremony",
		"🧧": "red_envelope",
		"🎀": "ribbon",
		"🎁": "wrapped_gift",
		"🎗": "reminder_ribbon",
		"🎟": "admission_tickets",
		"🎫": "ticket",
		"🎖": "military_medal",
		"🏆": "trophy",
		"🏅": "sports_medal",
		"🥇": "1st_place_medal",
		"🥈": "2nd_place_medal",
		"🥉": "3rd_place_medal",
		"⚽": "soccer_ball",
		"⚾": "baseball",
		"🥎": "softball",
		"🏀": "basketball",
		"🏐": "volleyball",
		"🏈": "american_football",
		"🏉": "rugby_football",
		"🎾": "tennis",
		"🥏": "flying_disc",
		"🎳": "bowling",
		"🏏": "cricket_game",
		"🏑": "field_hockey",
		"🏒": "ice_hockey",
		"🥍": "lacrosse",
		"🏓": "ping_pong",
		"🏸": "badminton",
		"🥊": "boxing_glove",
		"🥋": "martial_arts_uniform",
		"🥅": "goal_net",
		"⛳": "in_hole",
		"⛸": "ice_skate",
		"🎣": "fishing_pole",
		"🤿": "diving_mask",
		"🎽": "running_shirt",
		"🎿": "skis",
		"🛷": "sled",
		"🥌": "curling_stone",
		"🎯": "bullseye",
		"🪀": "yoyo",
		"🪁": "kite",
		"🔫": "water_pistol",
		"🎱": "pool_8_ball",
		"🔮": "crystal_ball",
		"🪄": "magic_wand",
		"🎮": "video_game",
		"🕹": "joystick",
		"🎰": "slot_machine",
		"🎲": "game_die",
		"🧩": "puzzle_piece",
		"🧸": "teddy_bear",
		"🪅": "piñata",
		"🪩": "mirror_ball",
		"🪆": "nesting_dolls",
		"♠": "spade_suit",
		"♥": "heart",
		"♦": "diamond_suit",
		"♣": "club_suit",
		"♟": "chess_pawn",
		"🃏": "joker",
		"🀄": "mahjong_red_dragon",
		"🎴": "flower_playing_cards",
		"🎭": "performing_arts",
		"🖼": "framed_picture",
		"🎨": "artist_palette",
		"🧵": "thread",
		"🪡": "sewing_needle",
		"🧶": "yarn",
		"🪢": "knot",
		"👓": "glasses",
		"🕶": "sunglasses",
		"🥽": "goggles",
		"🥼": "lab_coat",
		"🦺": "safety_vest",
		"👔": "necktie",
		"👕": "t_shirt",
		"👖": "jeans",
		"🧣": "scarf",
		"🧤": "gloves",
		"🧥": "coat",
		"🧦": "socks",
		"👗": "dress",
		"👘": "kimono",
		"🥻": "sari",
		"🩱": "one_piece_swimsuit",
		"🩲": "briefs",
		"🩳": "shorts",
		"👙": "bikini",
		"👚": "woman_s_clothes",
		"🪭": "folding_hand_fan",
		"👛": "purse",
		"👜": "handbag",
		"👝": "clutch_bag",
		"🛍": "shopping_bags",
		"🎒": "backpack",
		"🩴": "thong_sandal",
		"👞": "man_s_shoe",
		"👟": "running_shoe",
		"🥾": "hiking_boot",
		"🥿": "flat_shoe",
		"👠": "high_heeled_shoe",
		"👡": "woman_s_sandal",
		"🩰": "ballet_shoes",
		"👢": "woman_s_boot",
		"🪮": "hair_pick",
		"👑": "crown",
		"👒": "woman_s_hat",
		"🎩": "top_hat",
		"🎓": "graduation_cap",
		"🧢": "billed_cap",
		"🪖": "military_helmet",
		"⛑": "rescue_worker_s_helmet",
		"📿": "prayer_beads",
		"💄": "lipstick",
		"💍": "ring",
		"💎": "gem_stone",
		"🔇": "muted_speaker",
		"🔈": "speaker_low_volume",
		"🔉": "speaker_medium_volume",
		"🔊": "speaker_high_volume",
		"📢": "loudspeaker",
		"📣": "megaphone",
		"📯": "postal_horn",
		"🔔": "bell",
		"🔕": "bell_with_slash",
		"🎼": "musical_score",
		"🎵": "musical_note",
		"🎶": "musical_notes",
		"🎙": "studio_microphone",
		"🎚": "level_slider",
		"🎛": "control_knobs",
		"🎤": "microphone",
		"🎧": "headphone",
		"📻": "radio",
		"🎷": "saxophone",
		"🎺": "trumpet",
		"🪊": "trombone",
		"🪗": "accordion",
		"🎸": "guitar",
		"🎹": "musical_keyboard",
		"🎻": "violin",
		"🪕": "banjo",
		"🥁": "drum",
		"🪘": "long_drum",
		"🪇": "maracas",
		"🪈": "flute",
		"🪉": "harp",
		"📱": "mobile_phone",
		"📲": "mobile_phone_with_arrow",
		"☎": "telephone",
		"📞": "telephone_receiver",
		"📟": "pager",
		"📠": "fax_machine",
		"🔋": "battery",
		"🪫": "low_battery",
		"🔌": "electric_plug",
		"💻": "laptop",
		"🖥": "desktop_computer",
		"🖨": "printer",
		"⌨": "keyboard",
		"🖱": "computer_mouse",
		"🖲": "trackball",
		"💽": "computer_disk",
		"💾": "floppy_disk",
		"💿": "optical_disk",
		"📀": "dvd",
		"🧮": "abacus",
		"🎥": "movie_camera",
		"🎞": "film_frames",
		"📽": "film_projector",
		"🎬": "clapper_board",
		"📺": "television",
		"📷": "camera",
		"📸": "camera_with_flash",
		"📹": "video_camera",
		"📼": "videocassette",
		"🔍": "magnifying_glass_tilted_left",
		"🔎": "magnifying_glass_tilted_right",
		"🕯": "candle",
		"💡": "light_bulb",
		"🔦": "flashlight",
		"🏮": "red_paper_lantern",
		"🪔": "diya_lamp",
		"📔": "notebook_with_decorative_cover",
		"📕": "closed_book",
		"📖": "open_book",
		"📗": "green_book",
		"📘": "blue_book",
		"📙": "orange_book",
		"📚": "books",
		"📓": "notebook",
		"📒": "ledger",
		"📃": "page_with_curl",
		"📜": "scroll",
		"📄": "page_facing_up",
		"📰": "newspaper",
		"🗞": "rolled_up_newspaper",
		"📑": "bookmark_tabs",
		"🔖": "bookmark",
		"🏷": "label",
		"🪙": "coin",
		"💰": "money_bag",
		"🪎": "treasure_chest",
		"💴": "yen_banknote",
		"💵": "dollar_banknote",
		"💶": "euro_banknote",
		"💷": "pound_banknote",
		"💸": "money_with_wings",
		"💳": "credit_card",
		"🧾": "receipt",
		"💹": "chart_increasing_with_yen",
		"✉": "envelope",
		"📧": "e_mail",
		"📨": "incoming_envelope",
		"📩": "envelope_with_arrow",
		"📤": "outbox_tray",
		"📥": "inbox_tray",
		"📦": "package",
		"📫": "closed_mailbox_with_raised_flag",
		"📪": "closed_mailbox_with_lowered_flag",
		"📬": "open_mailbox_with_raised_flag",
		"📭": "open_mailbox_with_lowered_flag",
		"📮": "postbox",
		"🗳": "ballot_box_with_ballot",
		"✏": "pencil",
		"✒": "black_nib",
		"🖋": "fountain_pen",
		"🖊": "pen",
		"🖌": "paintbrush",
		"🖍": "crayon",
		"📝": "memo",
		"💼": "briefcase",
		"📁": "file_folder",
		"📂": "open_file_folder",
		"🗂": "card_index_dividers",
		"📅": "date",
		"📆": "tear_off_calendar",
		"🗒": "spiral_notepad",
		"🗓": "spiral_calendar",
		"📇": "card_index",
		"📈": "chart_increasing",
		"📉": "chart_decreasing",
		"📊": "bar_chart",
		"📋": "clipboard",
		"📌": "pushpin",
		"📍": "round_pushpin",
		"📎": "paperclip",
		"🖇": "linked_paperclips",
		"📏": "straight_ruler",
		"📐": "triangular_ruler",
		"✂": "scissors",
		"🗃": "card_file_box",
		"🗄": "file_cabinet",
		"🗑": "wastebasket",
		"🔒": "locked",
		"🔓": "unlocked",
		"🔏": "locked_with_pen",
		"🔐": "locked_with_key",
		"🔑": "key",
		"🗝": "old_key",
		"🔨": "hammer",
		"🪓": "axe",
		"⛏": "pick",
		"⚒": "hammer_and_pick",
		"🛠": "hammer_and_wrench",
		"🗡": "dagger",
		"⚔": "crossed_swords",
		"💣": "bomb",
		"🪃": "boomerang",
		"🏹": "bow_and_arrow",
		"🛡": "shield",
		"🪚": "carpentry_saw",
		"🔧": "wrench",
		"🪛": "screwdriver",
		"🔩": "nut_and_bolt",
		"⚙": "gear",
		"🗜": "clamp",
		"⚖": "balance_scale",
		"🦯": "white_cane",
		"🔗": "link",
		"⛓️‍💥": "broken_chain",
		"⛓": "chains",
		"🪝": "hook",
		"🧰": "toolbox",
		"🧲": "magnet",
		"🪜": "ladder",
		"🪏": "shovel",
		"⚗": "alembic",
		"🧪": "test_tube",
		"🧫": "petri_dish",
		"🧬": "dna",
		"🔬": "microscope",
		"🔭": "telescope",
		"📡": "satellite_antenna",
		"💉": "syringe",
		"🩸": "drop_of_blood",
		"💊": "pill",
		"🩹": "adhesive_bandage",
		"🩼": "crutch",
		"🩺": "stethoscope",
		"🩻": "x_ray",
		"🚪": "door",
		"🛗": "elevator",
		"🪞": "mirror",
		"🪟": "window",
		"🛏": "bed",
		"🛋": "couch_and_lamp",
		"🪑": "chair",
		"🚽": "toilet",
		"🪠": "plunger",
		"🚿": "shower",
		"🛁": "bathtub",
		"🪤": "mouse_trap",
		"🪒": "razor",
		"🧴": "lotion_bottle",
		"🧷": "safety_pin",
		"🧹": "broom",
		"🧺": "basket",
		"🧻": "roll_of_paper",
		"🪣": "bucket",
		"🧼": "soap",
		"🫧": "bubbles",
		"🪥": "toothbrush",
		"🧽": "sponge",
		"🧯": "fire_extinguisher",
		"🛒": "shopping_cart",
		"🚬": "cigarette",
		"⚰": "coffin",
		"🪦": "headstone",
		"⚱": "funeral_urn",
		"🧿": "nazar_amulet",
		"🪬": "hamsa",
		"🗿": "moai",
		"🪧": "placard",
		"🪪": "identification_card",
		"🏧": "atm_sign",
		"🚮": "litter_in_bin_sign",
		"🚰": "potable_water",
		"♿": "wheelchair_symbol",
		"🚹": "men_s_room",
		"🚺": "women_s_room",
		"🚻": "restroom",
		"🚼": "baby_symbol",
		"🚾": "water_closet",
		"🛂": "passport_control",
		"🛃": "customs",
		"🛄": "baggage_claim",
		"🛅": "left_luggage",
		"⚠": "warning",
		"🚸": "children_crossing",
		"⛔": "no_entry",
		"🚫": "prohibited",
		"🚳": "no_bicycles",
		"🚭": "no_smoking",
		"🚯": "no_littering",
		"🚱": "non_potable_water",
		"🚷": "no_pedestrians",
		"📵": "no_mobile_phones",
		"🔞": "no_one_under_eighteen",
		"☢": "radioactive",
		"☣": "biohazard",
		"⬆": "up_arrow",
		"↗": "up_right_arrow",
		"➡": "right_arrow",
		"↘": "down_right_arrow",
		"⬇": "down_arrow",
		"↙": "down_left_arrow",
		"⬅": "left_arrow",
		"↖": "up_left_arrow",
		"↕": "up_down_arrow",
		"↩": "right_arrow_curving_left",
		"↪": "left_arrow_curving_right",
		"⤴": "right_arrow_curving_up",
		"⤵": "right_arrow_curving_down",
		"🔃": "clockwise_vertical_arrows",
		"🔄": "counterclockwise_arrows_button",
		"🔙": "back_arrow",
		"🔚": "end_arrow",
		"🔛": "on_arrow",
		"🔜": "soon_arrow",
		"🔝": "top_arrow",
		"🛐": "place_of_worship",
		"⚛": "atom_symbol",
		"🕉": "om",
		"✡": "star_of_david",
		"☸": "wheel_of_dharma",
		"☯": "yin_yang",
		"✝": "latin_cross",
		"☦": "orthodox_cross",
		"☪": "star_and_crescent",
		"☮": "peace_symbol",
		"🕎": "menorah",
		"🔯": "dotted_six_pointed_star",
		"🪯": "khanda",
		"♈": "aries",
		"♉": "taurus",
		"♊": "gemini",
		"♋": "cancer",
		"♌": "leo",
		"♍": "virgo",
		"♎": "libra",
		"♏": "scorpio",
		"♐": "sagittarius",
		"♑": "capricorn",
		"♒": "aquarius",
		"♓": "pisces",
		"⛎": "ophiuchus",
		"🔀": "shuffle_tracks_button",
		"🔁": "repeat_button",
		"🔂": "repeat_single_button",
		"▶": "play_button",
		"⏩": "fast_forward_button",
		"⏭": "next_track_button",
		"⏯": "play_or_pause_button",
		"◀": "reverse_button",
		"⏪": "fast_reverse_button",
		"⏮": "last_track_button",
		"🔼": "upwards_button",
		"⏫": "fast_up_button",
		"🔽": "downwards_button",
		"⏬": "fast_down_button",
		"⏸": "pause_button",
		"⏹": "stop_button",
		"⏺": "record_button",
		"⏏": "eject_button",
		"🎦": "cinema",
		"🔅": "dim_button",
		"🔆": "bright_button",
		"📶": "antenna_bars",
		"🛜": "wireless",
		"📳": "vibration_mode",
		"📴": "mobile_phone_off",
		"♀": "female_sign",
		"♂": "male_sign",
		"⚧": "transgender_symbol",
		"✖": "multiply",
		"➕": "plus",
		"➖": "minus",
		"➗": "divide",
		"🟰": "heavy_equals_sign",
		"♾": "infinity",
		"‼": "double_exclamation_mark",
		"⁉": "exclamation_question_mark",
		"❓": "red_question_mark",
		"❔": "white_question_mark",
		"❕": "white_exclamation_mark",
		"❗": "red_exclamation_mark",
		"〰": "wavy_dash",
		"💱": "currency_exchange",
		"💲": "heavy_dollar_sign",
		"⚕": "medical_symbol",
		"♻": "recycling_symbol",
		"⚜": "fleur_de_lis",
		"🔱": "trident_emblem",
		"📛": "name_badge",
		"🔰": "japanese_symbol_for_beginner",
		"⭕": "hollow_red_circle",
		"✅": "white_check_mark",
		"☑": "check_box_with_check",
		"✔": "check_mark",
		"❌": "cross_mark",
		"❎": "cross_mark_button",
		"➰": "curly_loop",
		"➿": "double_curly_loop",
		"〽": "part_alternation_mark",
		"✳": "eight_spoked_asterisk",
		"✴": "eight_pointed_star",
		"❇": "sparkle",
		"🫟": "splatter",
		"#️⃣": "hash",
		"*️⃣": "asterisk",
		"0️⃣": "zero",
		"1️⃣": "one",
		"2️⃣": "two",
		"3️⃣": "three",
		"4️⃣": "four",
		"5️⃣": "five",
		"6️⃣": "six",
		"7️⃣": "seven",
		"8️⃣": "eight",
		"9️⃣": "nine",
		"🔟": "ten",
		"🔠": "input_latin_uppercase",
		"🔡": "input_latin_lowercase",
		"🔢": "1234",
		"🔣": "input_symbols",
		"🔤": "input_latin_letters",
		"🅰": "a_button_blood_type",
		"🆎": "ab_button_blood_type",
		"🅱": "b_button_blood_type",
		"🆑": "cl_button",
		"🆒": "cool_button",
		"🆓": "free_button",
		ℹ: "information_source",
		"🆔": "id_button",
		"Ⓜ": "circled_m",
		"🆕": "new_button",
		"🆖": "ng_button",
		"🅾": "o_button_blood_type",
		"🆗": "ok_button",
		"🅿": "p_button",
		"🆘": "sos_button",
		"🆙": "up_button",
		"🆚": "vs_button",
		"🈁": "japanese_here_button",
		"🈂": "japanese_service_charge_button",
		"🈷": "japanese_monthly_amount_button",
		"🈶": "japanese_not_free_of_charge_button",
		"🈯": "japanese_reserved_button",
		"🉐": "japanese_bargain_button",
		"🈹": "japanese_discount_button",
		"🈚": "japanese_free_of_charge_button",
		"🈲": "japanese_prohibited_button",
		"🉑": "japanese_acceptable_button",
		"🈸": "japanese_application_button",
		"🈴": "japanese_passing_grade_button",
		"🈳": "japanese_vacancy_button",
		"㊗": "japanese_congratulations_button",
		"㊙": "japanese_secret_button",
		"🈺": "japanese_open_for_business_button",
		"🈵": "japanese_no_vacancy_button",
		"🔴": "red_circle",
		"🟠": "orange_circle",
		"🟡": "yellow_circle",
		"🟢": "green_circle",
		"🔵": "blue_circle",
		"🟣": "purple_circle",
		"🟤": "brown_circle",
		"⚫": "black_circle",
		"⚪": "white_circle",
		"🟥": "red_square",
		"🟧": "orange_square",
		"🟨": "yellow_square",
		"🟩": "green_square",
		"🟦": "blue_square",
		"🟪": "purple_square",
		"🟫": "brown_square",
		"⬛": "black_large_square",
		"⬜": "white_large_square",
		"◼": "black_medium_square",
		"◻": "white_medium_square",
		"◾": "black_medium_small_square",
		"◽": "white_medium_small_square",
		"▪": "black_small_square",
		"▫": "white_small_square",
		"🔶": "large_orange_diamond",
		"🔷": "large_blue_diamond",
		"🔸": "small_orange_diamond",
		"🔹": "small_blue_diamond",
		"🔺": "red_triangle_pointed_up",
		"🔻": "red_triangle_pointed_down",
		"💠": "diamond_with_a_dot",
		"🔘": "radio_button",
		"🔳": "white_square_button",
		"🔲": "black_square_button",
		"🏁": "chequered_flag",
		"🚩": "triangular_flag",
		"🎌": "crossed_flags",
		"🏴": "black_flag",
		"🏳": "white_flag",
		"🏳️‍🌈": "rainbow_flag",
		"🏳️‍⚧️": "transgender_flag",
		"🏴‍☠️": "pirate_flag",
		"🇦🇨": "ascension_island",
		"🇦🇩": "andorra",
		"🇦🇪": "united_arab_emirates",
		"🇦🇫": "afghanistan",
		"🇦🇬": "antigua_barbuda",
		"🇦🇮": "anguilla",
		"🇦🇱": "albania",
		"🇦🇲": "armenia",
		"🇦🇴": "angola",
		"🇦🇶": "antarctica",
		"🇦🇷": "argentina",
		"🇦🇸": "american_samoa",
		"🇦🇹": "austria",
		"🇦🇺": "australia",
		"🇦🇼": "aruba",
		"🇦🇽": "åland_islands",
		"🇦🇿": "azerbaijan",
		"🇧🇦": "bosnia_herzegovina",
		"🇧🇧": "barbados",
		"🇧🇩": "bangladesh",
		"🇧🇪": "belgium",
		"🇧🇫": "burkina_faso",
		"🇧🇬": "bulgaria",
		"🇧🇭": "bahrain",
		"🇧🇮": "burundi",
		"🇧🇯": "benin",
		"🇧🇱": "st_barthelemy",
		"🇧🇲": "bermuda",
		"🇧🇳": "brunei",
		"🇧🇴": "bolivia",
		"🇧🇶": "caribbean_netherlands",
		"🇧🇷": "brazil",
		"🇧🇸": "bahamas",
		"🇧🇹": "bhutan",
		"🇧🇻": "bouvet_island",
		"🇧🇼": "botswana",
		"🇧🇾": "belarus",
		"🇧🇿": "belize",
		"🇨🇦": "canada",
		"🇨🇨": "cocos_keeling_islands",
		"🇨🇩": "congo_kinshasa",
		"🇨🇫": "central_african_republic",
		"🇨🇬": "congo_brazzaville",
		"🇨🇭": "switzerland",
		"🇨🇮": "côte_d_ivoire",
		"🇨🇰": "cook_islands",
		"🇨🇱": "chile",
		"🇨🇲": "cameroon",
		"🇨🇳": "china",
		"🇨🇴": "colombia",
		"🇨🇵": "clipperton_island",
		"🇨🇷": "costa_rica",
		"🇨🇺": "cuba",
		"🇨🇻": "cape_verde",
		"🇨🇼": "curaçao",
		"🇨🇽": "christmas_island",
		"🇨🇾": "cyprus",
		"🇨🇿": "czechia",
		"🇩🇪": "germany",
		"🇩🇬": "diego_garcia",
		"🇩🇯": "djibouti",
		"🇩🇰": "denmark",
		"🇩🇲": "dominica",
		"🇩🇴": "dominican_republic",
		"🇩🇿": "algeria",
		"🇪🇦": "ceuta_melilla",
		"🇪🇨": "ecuador",
		"🇪🇪": "estonia",
		"🇪🇬": "egypt",
		"🇪🇭": "western_sahara",
		"🇪🇷": "eritrea",
		"🇪🇸": "spain",
		"🇪🇹": "ethiopia",
		"🇪🇺": "european_union",
		"🇫🇮": "finland",
		"🇫🇯": "fiji",
		"🇫🇰": "falkland_islands",
		"🇫🇲": "micronesia",
		"🇫🇴": "faroe_islands",
		"🇫🇷": "france",
		"🇬🇦": "gabon",
		"🇬🇧": "united_kingdom",
		"🇬🇩": "grenada",
		"🇬🇪": "georgia",
		"🇬🇫": "french_guiana",
		"🇬🇬": "guernsey",
		"🇬🇭": "ghana",
		"🇬🇮": "gibraltar",
		"🇬🇱": "greenland",
		"🇬🇲": "gambia",
		"🇬🇳": "guinea",
		"🇬🇵": "guadeloupe",
		"🇬🇶": "equatorial_guinea",
		"🇬🇷": "greece",
		"🇬🇸": "south_georgia_south_sandwich_islands",
		"🇬🇹": "guatemala",
		"🇬🇺": "guam",
		"🇬🇼": "guinea_bissau",
		"🇬🇾": "guyana",
		"🇭🇰": "hong_kong_sar_china",
		"🇭🇲": "heard_mcdonald_islands",
		"🇭🇳": "honduras",
		"🇭🇷": "croatia",
		"🇭🇹": "haiti",
		"🇭🇺": "hungary",
		"🇮🇨": "canary_islands",
		"🇮🇩": "indonesia",
		"🇮🇪": "ireland",
		"🇮🇱": "israel",
		"🇮🇲": "isle_of_man",
		"🇮🇳": "india",
		"🇮🇴": "british_indian_ocean_territory",
		"🇮🇶": "iraq",
		"🇮🇷": "iran",
		"🇮🇸": "iceland",
		"🇮🇹": "italy",
		"🇯🇪": "jersey",
		"🇯🇲": "jamaica",
		"🇯🇴": "jordan",
		"🇯🇵": "japan",
		"🇰🇪": "kenya",
		"🇰🇬": "kyrgyzstan",
		"🇰🇭": "cambodia",
		"🇰🇮": "kiribati",
		"🇰🇲": "comoros",
		"🇰🇳": "st_kitts_nevis",
		"🇰🇵": "north_korea",
		"🇰🇷": "south_korea",
		"🇰🇼": "kuwait",
		"🇰🇾": "cayman_islands",
		"🇰🇿": "kazakhstan",
		"🇱🇦": "laos",
		"🇱🇧": "lebanon",
		"🇱🇨": "st_lucia",
		"🇱🇮": "liechtenstein",
		"🇱🇰": "sri_lanka",
		"🇱🇷": "liberia",
		"🇱🇸": "lesotho",
		"🇱🇹": "lithuania",
		"🇱🇺": "luxembourg",
		"🇱🇻": "latvia",
		"🇱🇾": "libya",
		"🇲🇦": "morocco",
		"🇲🇨": "monaco",
		"🇲🇩": "moldova",
		"🇲🇪": "montenegro",
		"🇲🇫": "st_martin",
		"🇲🇬": "madagascar",
		"🇲🇭": "marshall_islands",
		"🇲🇰": "north_macedonia",
		"🇲🇱": "mali",
		"🇲🇲": "myanmar_burma",
		"🇲🇳": "mongolia",
		"🇲🇴": "macao_sar_china",
		"🇲🇵": "northern_mariana_islands",
		"🇲🇶": "martinique",
		"🇲🇷": "mauritania",
		"🇲🇸": "montserrat",
		"🇲🇹": "malta",
		"🇲🇺": "mauritius",
		"🇲🇻": "maldives",
		"🇲🇼": "malawi",
		"🇲🇽": "mexico",
		"🇲🇾": "malaysia",
		"🇲🇿": "mozambique",
		"🇳🇦": "namibia",
		"🇳🇨": "new_caledonia",
		"🇳🇪": "niger",
		"🇳🇫": "norfolk_island",
		"🇳🇬": "nigeria",
		"🇳🇮": "nicaragua",
		"🇳🇱": "netherlands",
		"🇳🇴": "norway",
		"🇳🇵": "nepal",
		"🇳🇷": "nauru",
		"🇳🇺": "niue",
		"🇳🇿": "new_zealand",
		"🇴🇲": "oman",
		"🇵🇦": "panama",
		"🇵🇪": "peru",
		"🇵🇫": "french_polynesia",
		"🇵🇬": "papua_new_guinea",
		"🇵🇭": "philippines",
		"🇵🇰": "pakistan",
		"🇵🇱": "poland",
		"🇵🇲": "st_pierre_miquelon",
		"🇵🇳": "pitcairn_islands",
		"🇵🇷": "puerto_rico",
		"🇵🇸": "palestinian_territories",
		"🇵🇹": "portugal",
		"🇵🇼": "palau",
		"🇵🇾": "paraguay",
		"🇶🇦": "qatar",
		"🇷🇪": "reunion",
		"🇷🇴": "romania",
		"🇷🇸": "serbia",
		"🇷🇺": "russia",
		"🇷🇼": "rwanda",
		"🇸🇦": "saudi_arabia",
		"🇸🇧": "solomon_islands",
		"🇸🇨": "seychelles",
		"🇸🇩": "sudan",
		"🇸🇪": "sweden",
		"🇸🇬": "singapore",
		"🇸🇭": "st_helena",
		"🇸🇮": "slovenia",
		"🇸🇯": "svalbard_jan_mayen",
		"🇸🇰": "slovakia",
		"🇸🇱": "sierra_leone",
		"🇸🇲": "san_marino",
		"🇸🇳": "senegal",
		"🇸🇴": "somalia",
		"🇸🇷": "suriname",
		"🇸🇸": "south_sudan",
		"🇸🇹": "sao_tome_principe",
		"🇸🇻": "el_salvador",
		"🇸🇽": "sint_maarten",
		"🇸🇾": "syria",
		"🇸🇿": "eswatini",
		"🇹🇦": "tristan_da_cunha",
		"🇹🇨": "turks_caicos_islands",
		"🇹🇩": "chad",
		"🇹🇫": "french_southern_territories",
		"🇹🇬": "togo",
		"🇹🇭": "thailand",
		"🇹🇯": "tajikistan",
		"🇹🇰": "tokelau",
		"🇹🇱": "timor_leste",
		"🇹🇲": "turkmenistan",
		"🇹🇳": "tunisia",
		"🇹🇴": "tonga",
		"🇹🇷": "türkiye",
		"🇹🇹": "trinidad_tobago",
		"🇹🇻": "tuvalu",
		"🇹🇼": "taiwan",
		"🇹🇿": "tanzania",
		"🇺🇦": "ukraine",
		"🇺🇬": "uganda",
		"🇺🇲": "us_outlying_islands",
		"🇺🇳": "united_nations",
		"🇺🇸": "united_states",
		"🇺🇾": "uruguay",
		"🇺🇿": "uzbekistan",
		"🇻🇦": "vatican_city",
		"🇻🇨": "st_vincent_grenadines",
		"🇻🇪": "venezuela",
		"🇻🇬": "british_virgin_islands",
		"🇻🇮": "us_virgin_islands",
		"🇻🇳": "vietnam",
		"🇻🇺": "vanuatu",
		"🇼🇫": "wallis_futuna",
		"🇼🇸": "samoa",
		"🇽🇰": "kosovo",
		"🇾🇪": "yemen",
		"🇾🇹": "mayotte",
		"🇿🇦": "south_africa",
		"🇿🇲": "zambia",
		"🇿🇼": "zimbabwe",
		"🏴󠁧󠁢󠁥󠁮󠁧󠁿": "england",
		"🏴󠁧󠁢󠁳󠁣󠁴󠁿": "scotland",
		"🏴󠁧󠁢󠁷󠁬󠁳󠁿": "wales",
		"☻": "slight_smile",
		"♡": "heart"
	};
	const emojiReplacementRegex = "☻|♡|(?:[#*0-9]️⃣(?:️)?|[‼⁉ℹ↕-↙↩↪⌚⌛⌨⏏⏩-⏳⏸-⏺Ⓜ▪▫▶◀◻-◾☀-☄☎☑☔☕☘☠☢☣☦☪☮☯☸-☻♀♂♈-♓♟-♡♣♥♦♨♻♾♿⚒-⚗⚙⚛⚜⚠⚡⚧⚪⚫⚰⚱⚽⚾⛄⛅⛈⛎⛏⛑⛔⛩⛪⛰-⛵⛷⛸⛺⛽✂✅✈✉✏✒✔✖✝✡✨✳✴❄❇❌❎❓-❕❗❣➕-➗➡➰➿⤴⤵⬅-⬇⬛⬜⭐⭕〰〽㊗㊙](?:️)?|[☝✊-✍](?:(?:️|\ud83c[\udffb-\udfff](?:️)?))?|⛓(?:️(?:‍💥(?:️)?)?)?|⛹(?:(?:\ud83c[\udffb-\udfff](?:(?:️|‍[♀♂]️))?|️(?:‍[♀♂]️)?))?|❤(?:️(?:‍(?:🔥(?:️)?|🩹(?:️)?))?)?|\ud83c(?:[\udc04\udccf\udd70\udd71\udd7e\udd7f\udd8e\udd91-\udd9a\ude01\ude02\ude1a\ude2f\ude32-\ude3a\ude50\ude51\udf00-\udf21\udf24-\udf43\udf45-\udf4a\udf4c-\udf84\udf86-\udf93\udf96\udf97\udf99-\udf9b\udf9e-\udfc1\udfc5\udfc6\udfc8\udfc9\udfcd-\udff0\udff5\udff7-\udffa](?:️)?|\udde6\ud83c[\udde8-\uddec\uddee\uddf1\uddf2\uddf4\uddf6-\uddfa\uddfc\uddfd\uddff](?:️)?|\udde7\ud83c[\udde6\udde7\udde9-\uddef\uddf1-\uddf4\uddf6-\uddf9\uddfb\uddfc\uddfe\uddff](?:️)?|\udde8\ud83c[\udde6\udde8\udde9\uddeb-\uddee\uddf0-\uddf5\uddf7\uddfa-\uddff](?:️)?|\udde9\ud83c[\uddea\uddec\uddef\uddf0\uddf2\uddf4\uddff](?:️)?|\uddea\ud83c[\udde6\udde8\uddea\uddec\udded\uddf7-\uddfa](?:️)?|\uddeb\ud83c[\uddee-\uddf0\uddf2\uddf4\uddf7](?:️)?|\uddec\ud83c[\udde6\udde7\udde9-\uddee\uddf1-\uddf3\uddf5-\uddfa\uddfc\uddfe](?:️)?|\udded\ud83c[\uddf0\uddf2\uddf3\uddf7\uddf9\uddfa](?:️)?|\uddee\ud83c[\udde8-\uddea\uddf1-\uddf4\uddf6-\uddf9](?:️)?|\uddef\ud83c[\uddea\uddf2\uddf4\uddf5](?:️)?|\uddf0\ud83c[\uddea\uddec-\uddee\uddf2\uddf3\uddf5\uddf7\uddfc\uddfe\uddff](?:️)?|\uddf1\ud83c[\udde6-\udde8\uddee\uddf0\uddf7-\uddfb\uddfe](?:️)?|\uddf2\ud83c[\udde6\udde8-\udded\uddf0-\uddff](?:️)?|\uddf3\ud83c[\udde6\udde8\uddea-\uddec\uddee\uddf1\uddf4\uddf5\uddf7\uddfa\uddff](?:️)?|\uddf4🇲(?:️)?|\uddf5\ud83c[\udde6\uddea-\udded\uddf0-\uddf3\uddf7-\uddf9\uddfc\uddfe](?:️)?|\uddf6🇦(?:️)?|\uddf7\ud83c[\uddea\uddf4\uddf8\uddfa\uddfc](?:️)?|\uddf8\ud83c[\udde6-\uddea\uddec-\uddf4\uddf7-\uddf9\uddfb\uddfd-\uddff](?:️)?|\uddf9\ud83c[\udde6\udde8\udde9\uddeb-\udded\uddef-\uddf4\uddf7\uddf9\uddfb\uddfc\uddff](?:️)?|\uddfa\ud83c[\udde6\uddec\uddf2\uddf3\uddf8\uddfe\uddff](?:️)?|\uddfb\ud83c[\udde6\udde8\uddea\uddec\uddee\uddf3\uddfa](?:️)?|\uddfc\ud83c[\uddeb\uddf8](?:️)?|\uddfd🇰(?:️)?|\uddfe\ud83c[\uddea\uddf9](?:️)?|\uddff\ud83c[\udde6\uddf2\uddfc](?:️)?|\udf44(?:(?:️|‍🟫(?:️)?))?|\udf4b(?:(?:️|‍🟩(?:️)?))?|[\udf85\udfc2\udfc7](?:(?:️|\ud83c[\udffb-\udfff](?:️)?))?|[\udfc3\udfc4\udfca](?:(?:️|‍[♀♂]️|\ud83c[\udffb-\udfff](?:(?:️|‍[♀♂]️))?))?|[\udfcb\udfcc](?:(?:\ud83c[\udffb-\udfff](?:(?:️|‍[♀♂]️))?|️(?:‍[♀♂]️)?))?|\udff3(?:️(?:‍(?:⚧️|🌈(?:️)?))?)?|\udff4(?:(?:️|‍☠️|󠁧󠁢\udb40(?:\udc65󠁮󠁧󠁿(?:️)?|\udc73󠁣󠁴󠁿(?:️)?|\udc77󠁬󠁳󠁿(?:️)?)))?)|\ud83d(?:[\udc00-\udc07\udc09-\udc14\udc16-\udc25\udc27-\udc3a\udc3c-\udc40\udc44\udc45\udc51-\udc65\udc6a\udc79-\udc7b\udc7d-\udc80\udc84\udc88-\udc8e\udc90\udc92-\udca9\udcab-\udcfd\udcff-\udd3d\udd49-\udd4e\udd50-\udd67\udd6f\udd70\udd73\udd76-\udd79\udd87\udd8a-\udd8d\udda4\udda5\udda8\uddb1\uddb2\uddbc\uddc2-\uddc4\uddd1-\uddd3\udddc-\uddde\udde1\udde3\udde8\uddef\uddf3\uddfa-\ude2d\ude2f-\ude34\ude37-\ude41\ude43\ude44\ude48-\ude4a\ude80-\udea2\udea4-\udeb3\udeb7-\udebf\udec1-\udec5\udecb\udecd-\uded2\uded5-\uded8\udedc-\udee5\udee9\udeeb\udeec\udef0\udef3-\udefc\udfe0-\udfeb\udff0](?:️)?|\udc08(?:(?:️|‍⬛(?:️)?))?|\udc15(?:(?:️|‍🦺(?:️)?))?|\udc26(?:(?:️|‍(?:⬛(?:️)?|🔥(?:️)?)))?|\udc3b(?:(?:️|‍❄️))?|\udc41(?:️(?:‍🗨️)?)?|[\udc42\udc43\udc46-\udc50\udc66\udc67\udc6b-\udc6d\udc72\udc74-\udc76\udc78\udc7c\udc83\udc85\udc8f\udc91\udcaa\udd74\udd7a\udd90\udd95\udd96\ude4c\ude4f\udec0\udecc](?:(?:️|\ud83c[\udffb-\udfff](?:️)?))?|\udc68(?:(?:️|‍(?:[⚕⚖✈]️|❤️‍\ud83d(?:\udc68(?:️)?|\udc8b‍👨(?:️)?)|\ud83c[\udf3e\udf73\udf7c\udf93\udfa4\udfa8\udfeb\udfed](?:️)?|\ud83d(?:\udc66(?:(?:️|‍👦(?:️)?))?|\udc67(?:(?:️|‍\ud83d[\udc66\udc67](?:️)?))?|[\udc68\udc69]‍\ud83d(?:\udc66(?:(?:️|‍👦(?:️)?))?|\udc67(?:(?:️|‍\ud83d[\udc66\udc67](?:️)?))?)|[\udcbb\udcbc\udd27\udd2c\ude80\ude92](?:️)?)|\ud83e[\uddaf-\uddb3\uddbc\uddbd](?:️)?)|\ud83c[\udffb-\udfff](?:(?:️|‍(?:[⚕⚖✈]️|❤️‍\ud83d(?:\udc68(?:️)?|\udc8b‍👨(?:️)?)|\ud83c[\udf3e\udf73\udf7c\udf93\udfa4\udfa8\udfeb\udfed](?:️)?|\ud83d[\udcbb\udcbc\udd27\udd2c\ude80\ude92](?:️)?|\ud83e[\uddaf-\uddb3\uddbc\uddbd](?:️)?)))?))?|\udc69(?:(?:️|‍(?:[⚕⚖✈]️|❤️‍\ud83d(?:[\udc68\udc69](?:️)?|\udc8b‍\ud83d[\udc68\udc69](?:️)?)|\ud83c[\udf3e\udf73\udf7c\udf93\udfa4\udfa8\udfeb\udfed](?:️)?|\ud83d(?:\udc66(?:(?:️|‍👦(?:️)?))?|\udc67(?:(?:️|‍\ud83d[\udc66\udc67](?:️)?))?|\udc69‍\ud83d(?:\udc66(?:(?:️|‍👦(?:️)?))?|\udc67(?:(?:️|‍\ud83d[\udc66\udc67](?:️)?))?)|[\udcbb\udcbc\udd27\udd2c\ude80\ude92](?:️)?)|\ud83e[\uddaf-\uddb3\uddbc\uddbd](?:️)?)|\ud83c[\udffb-\udfff](?:(?:️|‍(?:[⚕⚖✈]️|❤️‍\ud83d(?:[\udc68\udc69](?:️)?|\udc8b‍\ud83d[\udc68\udc69](?:️)?)|\ud83c[\udf3e\udf73\udf7c\udf93\udfa4\udfa8\udfeb\udfed](?:️)?|\ud83d[\udcbb\udcbc\udd27\udd2c\ude80\ude92](?:️)?|\ud83e[\uddaf-\uddb3\uddbc\uddbd](?:️)?)))?))?|[\udc6e\udc70\udc71\udc73\udc77\udc81\udc82\udc86\udc87\ude45-\ude47\ude4b\ude4d\ude4e\udea3\udeb4-\udeb6](?:(?:️|‍[♀♂]️|\ud83c[\udffb-\udfff](?:(?:️|‍[♀♂]️))?))?|\udc6f(?:(?:️|‍[♀♂]️))?|\udd75(?:(?:\ud83c[\udffb-\udfff](?:(?:️|‍[♀♂]️))?|️(?:‍[♀♂]️)?))?|\ude2e(?:(?:️|‍💨(?:️)?))?|\ude35(?:(?:️|‍💫(?:️)?))?|\ude36(?:(?:️|‍🌫️))?|\ude42(?:(?:️|‍[↔↕]️))?)|\ud83e(?:[\udd0c\udd0f\udd18-\udd1f\udd30-\udd34\udd36\udd77\uddb5\uddb6\uddbb\uddd2\uddd3\uddd5\udec3-\udec5\udef0-\udef8](?:(?:️|\ud83c[\udffb-\udfff](?:️)?))?|[\udd0d\udd0e\udd10-\udd17\udd20-\udd25\udd27-\udd2f\udd3a\udd3f-\udd45\udd47-\udd76\udd78-\uddaf\uddb4\uddb7\uddba\uddbc-\uddcc\uddd0\udde0-\uddff\ude70-\ude7c\ude80-\ude8a\ude8e-\udec2\udec6\udec8\udecd-\udedc\udedf-\udeea\udeef](?:️)?|[\udd26\udd35\udd37-\udd39\udd3d\udd3e\uddb8\uddb9\uddcd-\uddcf\uddd4\uddd6-\udddd](?:(?:️|‍[♀♂]️|\ud83c[\udffb-\udfff](?:(?:️|‍[♀♂]️))?))?|[\udd3c\uddde\udddf](?:(?:️|‍[♀♂]️))?|\uddd1(?:(?:️|‍(?:[⚕⚖✈]️|\ud83c[\udf3e\udf73\udf7c\udf84\udf93\udfa4\udfa8\udfeb\udfed](?:️)?|\ud83d[\udcbb\udcbc\udd27\udd2c\ude80\ude92](?:️)?|\ud83e(?:\udd1d‍🧑(?:️)?|[\uddaf-\uddb3\uddbc\uddbd\ude70](?:️)?|\uddd1‍🧒(?:(?:️|‍🧒(?:️)?))?|\uddd2(?:(?:️|‍🧒(?:️)?))?))|\ud83c[\udffb-\udfff](?:(?:️|‍(?:[⚕⚖✈]️|\ud83c[\udf3e\udf73\udf7c\udf84\udf93\udfa4\udfa8\udfeb\udfed](?:️)?|\ud83d[\udcbb\udcbc\udd27\udd2c\ude80\ude92](?:️)?|\ud83e[\uddaf-\uddb3\uddbc\uddbd\ude70](?:️)?)))?))?))";

// ../discourse/pretty-text/emoji/version.ts
	var version_exports = /* @__PURE__ */ __exportAll$1({ IMAGE_VERSION: () => "16" });
	const IMAGE_VERSION = "16";

// ../discourse/pretty-text/emoji.ts
	var emoji_exports$1 = /* @__PURE__ */ __exportAll$1({
		buildAnimatedEmojiUrl: () => buildAnimatedEmojiUrl,
		buildEmojiUrl: () => buildEmojiUrl,
		emojiExists: () => emojiExists,
		emojiReplacementRegex: () => emojiReplacementRegex,
		emojiSearch: () => emojiSearch,
		isCustomEmoji: () => isCustomEmoji,
		isSkinTonableEmoji: () => isSkinTonableEmoji,
		normalizeEmoji: () => normalizeEmoji,
		performEmojiEscape: () => performEmojiEscape,
		performEmojiUnescape: () => performEmojiUnescape,
		registerEmoji: () => registerEmoji
	});
	const extendedEmojiMap = /* @__PURE__ */ new Map();
	/**
	* Registers a custom emoji.
	*
	* @param code - The emoji name. It is lowercased.
	* @param url - The url of the emoji image.
	* @param group - The group the emoji is listed under.
	*/
	function registerEmoji(code, url, group) {
		code = code.toLowerCase();
		extendedEmojiMap.set(code, {
			url,
			group
		});
	}
	function textEmojiRegex(inlineEmoji) {
		return inlineEmoji ? /:[^\s:]+(?::t\d)?:?/g : /\B:[^\s:]+(?::t\d)?:?\B/g;
	}
	const aliasMap = /* @__PURE__ */ new Map();
	Object.entries(aliases).forEach(([name, list]) => {
		list.forEach((alias) => aliasMap.set(alias, name));
	});
	function isReplaceableInlineEmoji(string, index, inlineEmoji) {
		if (inlineEmoji) return true;
		const beforeEmoji = string.slice(0, index);
		return beforeEmoji.length === 0 || /(?:\s|[>.,\/#!$%^&*;:{}=\-_`~()])$/.test(beforeEmoji) || new RegExp(`(?:${emojiReplacementRegex})$`, "g").test(beforeEmoji);
	}
	/**
	* Renders the emoji codes, unicode emojis and emoticons in a text as images.
	*
	* @param string - The text to render.
	* @param opts - The emoji options.
	* @returns The rendered HTML, or `undefined` when the text is empty.
	*/
	function performEmojiUnescape(string, opts) {
		if (!string) return;
		const allTranslations = Object.assign({}, translations, opts.customEmojiTranslation || {});
		const replacementFunction = (m, index) => {
			const isEmoticon = opts.enableEmojiShortcuts && !!allTranslations[m];
			const isUnicodeEmoticon = !!replacements[m] || !!replacements[m[0]];
			let emojiVal;
			if (isEmoticon) emojiVal = allTranslations[m];
			else if (isUnicodeEmoticon) emojiVal = replacements[m] || replacements[m[0]];
			else emojiVal = m.slice(1, m.length - 1);
			const hasEndingColon = m.lastIndexOf(":") === m.length - 1;
			const url = buildEmojiUrl(emojiVal, opts);
			let classes = isCustomEmoji(emojiVal, opts) ? "emoji emoji-custom" : "emoji";
			if (opts.class) classes += ` ${opts.class}`;
			if (opts.emojiDenyList?.includes(emojiVal)) return "";
			const isReplaceable = (isEmoticon || hasEndingColon || isUnicodeEmoticon) && isReplaceableInlineEmoji(string, index, opts.inlineEmoji);
			const title = opts.title ?? emojiVal;
			const alt = opts.alt ?? opts.title ?? emojiVal;
			const tabIndex = opts.tabIndex ? ` tabindex='${opts.tabIndex}'` : "";
			return url && isReplaceable ? `<img width="20" height="20" src='${url}' ${opts.skipTitle ? "" : `title='${title}'`} ${opts.lazy ? "loading='lazy' " : ""}alt='${alt}' class='${classes}'${tabIndex}>` : m;
		};
		return string.replace(new RegExp(emojiReplacementRegex, "g"), replacementFunction).replace(textEmojiRegex(opts.inlineEmoji), replacementFunction);
	}
	/**
	* Turns the unicode emojis in a text into emoji codes, and its emoticons too
	* when `emojiShortcuts` is set.
	*
	* @param string - The text to escape.
	* @param opts - The emoji options.
	* @returns The escaped text.
	*/
	function performEmojiEscape(string, opts) {
		const allTranslations = Object.assign({}, translations, opts.customEmojiTranslation || {});
		const replacementFunction = (m, index) => {
			if (isReplaceableInlineEmoji(string, index, opts.inlineEmoji)) {
				if (allTranslations[m]) return opts.emojiShortcuts ? `:${allTranslations[m]}:` : m;
				else if (replacements[m]) return `:${replacements[m]}:`;
				else if (replacements[m[0]]) return `:${replacements[m[0]]}:`;
			}
			return m;
		};
		return string.replace(new RegExp(emojiReplacementRegex, "g"), replacementFunction).replace(textEmojiRegex(opts.inlineEmoji), replacementFunction);
	}
	/**
	* Checks whether an emoji is a registered or custom one.
	*
	* @param code - The emoji name.
	* @param opts - The emoji options with the custom emojis.
	* @returns `true` when it is custom, otherwise `false` or `undefined`.
	*/
	function isCustomEmoji(code, opts) {
		code = code.toLowerCase();
		return extendedEmojiMap.has(code) || opts?.customEmoji?.hasOwnProperty(code);
	}
	/**
	* Builds the image url of an emoji.
	*
	* @param code - The emoji name, with an optional skin tone such as `:t3`.
	* @param opts - The emoji options.
	* @returns The url, or `undefined` when the emoji is unknown or the options
	*   lack what a standard emoji url needs.
	*/
	function buildEmojiUrl(code, opts) {
		let url;
		code = String(code).toLowerCase();
		if (extendedEmojiMap.has(code)) url = extendedEmojiMap.get(code).url;
		if (opts.customEmoji?.[code]) url = opts.customEmoji[code].url || opts.customEmoji[code];
		if (!url && opts.emojiSet) url = standardEmojiUrl(code, opts.emojiSet, "png", opts);
		if (url) url = `${url}?v=${"16"}`;
		return url;
	}
	/**
	* Builds the animated image url of a standard emoji.
	*
	* Only some standard emojis are animated, so this URL may not exist.
	*
	* @param code - The emoji name.
	* @param opts - The emoji options.
	* @returns The url, or `undefined` for a custom or unknown emoji.
	*/
	function buildAnimatedEmojiUrl(code, opts) {
		code = String(code).toLowerCase();
		if (isCustomEmoji(code, opts)) return;
		const url = standardEmojiUrl(code, "noto_animated", "avif", opts);
		if (url) return `${url}?v=${"16"}`;
	}
	function standardEmojiUrl(code, set, extension, opts) {
		const noToneMatch = code.match(/([^:]+):?/);
		if (opts.getURL && noToneMatch && (emojis.has(noToneMatch[1]) || aliasMap.has(noToneMatch[1]))) {
			const emojiBasePath = opts.emojiCDNUrl || "/images/emoji";
			return opts.getURL(`${emojiBasePath}/${set}/${code.replace(/:t/, "/")}.${extension}`);
		}
	}
	function emojiExists(code) {
		code = code.toLowerCase();
		return extendedEmojiMap.has(code) || emojis.has(code) || aliasMap.has(code);
	}
	/**
	* Resolves an emoji name or alias to the emoji's name.
	*
	* @param code - The emoji name or alias.
	* @returns The emoji name, or `undefined` when the emoji is unknown.
	*/
	function normalizeEmoji(code) {
		code = code.toLowerCase();
		if (extendedEmojiMap.get(code) || emojis.has(code)) return code;
		return aliasMap.get(code);
	}
	let toSearch;
	/**
	* Finds the emojis whose name contains a term. Names that start with the term
	* come first.
	*
	* @param term - The text to find.
	* @param options - The search options.
	* @returns The matching emoji names.
	*/
	function emojiSearch(term, options) {
		const maxResults = options?.maxResults;
		const diversity = options?.diversity;
		const exclude = options?.exclude || [];
		if (maxResults === 0) return [];
		if (!toSearch) toSearch = [...emojis.keys(), ...extendedEmojiMap.keys()].sort();
		const results = [];
		function addResult(t) {
			const val = aliasMap.get(t) || t;
			if (!results.includes(val) && !exclude.includes(val)) {
				if (diversity && diversity > 1 && isSkinTonableEmoji(val)) results.push(`${val}:t${diversity}`);
				else results.push(val);
			}
		}
		for (const item of toSearch) if (item.startsWith(term)) addResult(item);
		if (options?.searchAliases) {
			for (const [key, value] of Object.entries(options.searchAliases)) for (const item of value) if (item.startsWith(term)) addResult(key);
		}
		for (const item of toSearch) if (item.indexOf(term) > 0) addResult(item);
		if (maxResults) return results.slice(0, maxResults);
		else return results;
	}
	/**
	* Returns true if the given emoji term is skin tonable.
	*
	* A skin tonable emoji is one that can be suffixed with a tone modifier (e.g. :t1:, :t2:, etc.)
	* to change the skin tone of the emoji.
	*
	* If the emoji already has a tone modifier, it is not considered skin tonable.
	*
	* @param term - The emoji term to check, with or without colons or tone modifiers.
	* @returns True if the emoji is skin tonable, false otherwise.
	*/
	function isSkinTonableEmoji(term) {
		if (/:t[1-6]:?$/.test(term)) return false;
		const match = term.split(":").filter(Boolean)[0];
		if (match) return tonableEmojis.includes(match);
		return false;
	}

// ../../node_modules/.pnpm/cssfilter@0.0.10/node_modules/cssfilter/lib/default.js
	var require_default$1 = /* @__PURE__ */ __commonJSMin(((exports) => {
		/**
		* cssfilter
		*
		* @author 老雷<leizongmin@gmail.com>
		*/
		function getDefaultWhiteList() {
			var whiteList = {};
			whiteList["align-content"] = false;
			whiteList["align-items"] = false;
			whiteList["align-self"] = false;
			whiteList["alignment-adjust"] = false;
			whiteList["alignment-baseline"] = false;
			whiteList["all"] = false;
			whiteList["anchor-point"] = false;
			whiteList["animation"] = false;
			whiteList["animation-delay"] = false;
			whiteList["animation-direction"] = false;
			whiteList["animation-duration"] = false;
			whiteList["animation-fill-mode"] = false;
			whiteList["animation-iteration-count"] = false;
			whiteList["animation-name"] = false;
			whiteList["animation-play-state"] = false;
			whiteList["animation-timing-function"] = false;
			whiteList["azimuth"] = false;
			whiteList["backface-visibility"] = false;
			whiteList["background"] = true;
			whiteList["background-attachment"] = true;
			whiteList["background-clip"] = true;
			whiteList["background-color"] = true;
			whiteList["background-image"] = true;
			whiteList["background-origin"] = true;
			whiteList["background-position"] = true;
			whiteList["background-repeat"] = true;
			whiteList["background-size"] = true;
			whiteList["baseline-shift"] = false;
			whiteList["binding"] = false;
			whiteList["bleed"] = false;
			whiteList["bookmark-label"] = false;
			whiteList["bookmark-level"] = false;
			whiteList["bookmark-state"] = false;
			whiteList["border"] = true;
			whiteList["border-bottom"] = true;
			whiteList["border-bottom-color"] = true;
			whiteList["border-bottom-left-radius"] = true;
			whiteList["border-bottom-right-radius"] = true;
			whiteList["border-bottom-style"] = true;
			whiteList["border-bottom-width"] = true;
			whiteList["border-collapse"] = true;
			whiteList["border-color"] = true;
			whiteList["border-image"] = true;
			whiteList["border-image-outset"] = true;
			whiteList["border-image-repeat"] = true;
			whiteList["border-image-slice"] = true;
			whiteList["border-image-source"] = true;
			whiteList["border-image-width"] = true;
			whiteList["border-left"] = true;
			whiteList["border-left-color"] = true;
			whiteList["border-left-style"] = true;
			whiteList["border-left-width"] = true;
			whiteList["border-radius"] = true;
			whiteList["border-right"] = true;
			whiteList["border-right-color"] = true;
			whiteList["border-right-style"] = true;
			whiteList["border-right-width"] = true;
			whiteList["border-spacing"] = true;
			whiteList["border-style"] = true;
			whiteList["border-top"] = true;
			whiteList["border-top-color"] = true;
			whiteList["border-top-left-radius"] = true;
			whiteList["border-top-right-radius"] = true;
			whiteList["border-top-style"] = true;
			whiteList["border-top-width"] = true;
			whiteList["border-width"] = true;
			whiteList["bottom"] = false;
			whiteList["box-decoration-break"] = true;
			whiteList["box-shadow"] = true;
			whiteList["box-sizing"] = true;
			whiteList["box-snap"] = true;
			whiteList["box-suppress"] = true;
			whiteList["break-after"] = true;
			whiteList["break-before"] = true;
			whiteList["break-inside"] = true;
			whiteList["caption-side"] = false;
			whiteList["chains"] = false;
			whiteList["clear"] = true;
			whiteList["clip"] = false;
			whiteList["clip-path"] = false;
			whiteList["clip-rule"] = false;
			whiteList["color"] = true;
			whiteList["color-interpolation-filters"] = true;
			whiteList["column-count"] = false;
			whiteList["column-fill"] = false;
			whiteList["column-gap"] = false;
			whiteList["column-rule"] = false;
			whiteList["column-rule-color"] = false;
			whiteList["column-rule-style"] = false;
			whiteList["column-rule-width"] = false;
			whiteList["column-span"] = false;
			whiteList["column-width"] = false;
			whiteList["columns"] = false;
			whiteList["contain"] = false;
			whiteList["content"] = false;
			whiteList["counter-increment"] = false;
			whiteList["counter-reset"] = false;
			whiteList["counter-set"] = false;
			whiteList["crop"] = false;
			whiteList["cue"] = false;
			whiteList["cue-after"] = false;
			whiteList["cue-before"] = false;
			whiteList["cursor"] = false;
			whiteList["direction"] = false;
			whiteList["display"] = true;
			whiteList["display-inside"] = true;
			whiteList["display-list"] = true;
			whiteList["display-outside"] = true;
			whiteList["dominant-baseline"] = false;
			whiteList["elevation"] = false;
			whiteList["empty-cells"] = false;
			whiteList["filter"] = false;
			whiteList["flex"] = false;
			whiteList["flex-basis"] = false;
			whiteList["flex-direction"] = false;
			whiteList["flex-flow"] = false;
			whiteList["flex-grow"] = false;
			whiteList["flex-shrink"] = false;
			whiteList["flex-wrap"] = false;
			whiteList["float"] = false;
			whiteList["float-offset"] = false;
			whiteList["flood-color"] = false;
			whiteList["flood-opacity"] = false;
			whiteList["flow-from"] = false;
			whiteList["flow-into"] = false;
			whiteList["font"] = true;
			whiteList["font-family"] = true;
			whiteList["font-feature-settings"] = true;
			whiteList["font-kerning"] = true;
			whiteList["font-language-override"] = true;
			whiteList["font-size"] = true;
			whiteList["font-size-adjust"] = true;
			whiteList["font-stretch"] = true;
			whiteList["font-style"] = true;
			whiteList["font-synthesis"] = true;
			whiteList["font-variant"] = true;
			whiteList["font-variant-alternates"] = true;
			whiteList["font-variant-caps"] = true;
			whiteList["font-variant-east-asian"] = true;
			whiteList["font-variant-ligatures"] = true;
			whiteList["font-variant-numeric"] = true;
			whiteList["font-variant-position"] = true;
			whiteList["font-weight"] = true;
			whiteList["grid"] = false;
			whiteList["grid-area"] = false;
			whiteList["grid-auto-columns"] = false;
			whiteList["grid-auto-flow"] = false;
			whiteList["grid-auto-rows"] = false;
			whiteList["grid-column"] = false;
			whiteList["grid-column-end"] = false;
			whiteList["grid-column-start"] = false;
			whiteList["grid-row"] = false;
			whiteList["grid-row-end"] = false;
			whiteList["grid-row-start"] = false;
			whiteList["grid-template"] = false;
			whiteList["grid-template-areas"] = false;
			whiteList["grid-template-columns"] = false;
			whiteList["grid-template-rows"] = false;
			whiteList["hanging-punctuation"] = false;
			whiteList["height"] = true;
			whiteList["hyphens"] = false;
			whiteList["icon"] = false;
			whiteList["image-orientation"] = false;
			whiteList["image-resolution"] = false;
			whiteList["ime-mode"] = false;
			whiteList["initial-letters"] = false;
			whiteList["inline-box-align"] = false;
			whiteList["justify-content"] = false;
			whiteList["justify-items"] = false;
			whiteList["justify-self"] = false;
			whiteList["left"] = false;
			whiteList["letter-spacing"] = true;
			whiteList["lighting-color"] = true;
			whiteList["line-box-contain"] = false;
			whiteList["line-break"] = false;
			whiteList["line-grid"] = false;
			whiteList["line-height"] = false;
			whiteList["line-snap"] = false;
			whiteList["line-stacking"] = false;
			whiteList["line-stacking-ruby"] = false;
			whiteList["line-stacking-shift"] = false;
			whiteList["line-stacking-strategy"] = false;
			whiteList["list-style"] = true;
			whiteList["list-style-image"] = true;
			whiteList["list-style-position"] = true;
			whiteList["list-style-type"] = true;
			whiteList["margin"] = true;
			whiteList["margin-bottom"] = true;
			whiteList["margin-left"] = true;
			whiteList["margin-right"] = true;
			whiteList["margin-top"] = true;
			whiteList["marker-offset"] = false;
			whiteList["marker-side"] = false;
			whiteList["marks"] = false;
			whiteList["mask"] = false;
			whiteList["mask-box"] = false;
			whiteList["mask-box-outset"] = false;
			whiteList["mask-box-repeat"] = false;
			whiteList["mask-box-slice"] = false;
			whiteList["mask-box-source"] = false;
			whiteList["mask-box-width"] = false;
			whiteList["mask-clip"] = false;
			whiteList["mask-image"] = false;
			whiteList["mask-origin"] = false;
			whiteList["mask-position"] = false;
			whiteList["mask-repeat"] = false;
			whiteList["mask-size"] = false;
			whiteList["mask-source-type"] = false;
			whiteList["mask-type"] = false;
			whiteList["max-height"] = true;
			whiteList["max-lines"] = false;
			whiteList["max-width"] = true;
			whiteList["min-height"] = true;
			whiteList["min-width"] = true;
			whiteList["move-to"] = false;
			whiteList["nav-down"] = false;
			whiteList["nav-index"] = false;
			whiteList["nav-left"] = false;
			whiteList["nav-right"] = false;
			whiteList["nav-up"] = false;
			whiteList["object-fit"] = false;
			whiteList["object-position"] = false;
			whiteList["opacity"] = false;
			whiteList["order"] = false;
			whiteList["orphans"] = false;
			whiteList["outline"] = false;
			whiteList["outline-color"] = false;
			whiteList["outline-offset"] = false;
			whiteList["outline-style"] = false;
			whiteList["outline-width"] = false;
			whiteList["overflow"] = false;
			whiteList["overflow-wrap"] = false;
			whiteList["overflow-x"] = false;
			whiteList["overflow-y"] = false;
			whiteList["padding"] = true;
			whiteList["padding-bottom"] = true;
			whiteList["padding-left"] = true;
			whiteList["padding-right"] = true;
			whiteList["padding-top"] = true;
			whiteList["page"] = false;
			whiteList["page-break-after"] = false;
			whiteList["page-break-before"] = false;
			whiteList["page-break-inside"] = false;
			whiteList["page-policy"] = false;
			whiteList["pause"] = false;
			whiteList["pause-after"] = false;
			whiteList["pause-before"] = false;
			whiteList["perspective"] = false;
			whiteList["perspective-origin"] = false;
			whiteList["pitch"] = false;
			whiteList["pitch-range"] = false;
			whiteList["play-during"] = false;
			whiteList["position"] = false;
			whiteList["presentation-level"] = false;
			whiteList["quotes"] = false;
			whiteList["region-fragment"] = false;
			whiteList["resize"] = false;
			whiteList["rest"] = false;
			whiteList["rest-after"] = false;
			whiteList["rest-before"] = false;
			whiteList["richness"] = false;
			whiteList["right"] = false;
			whiteList["rotation"] = false;
			whiteList["rotation-point"] = false;
			whiteList["ruby-align"] = false;
			whiteList["ruby-merge"] = false;
			whiteList["ruby-position"] = false;
			whiteList["shape-image-threshold"] = false;
			whiteList["shape-outside"] = false;
			whiteList["shape-margin"] = false;
			whiteList["size"] = false;
			whiteList["speak"] = false;
			whiteList["speak-as"] = false;
			whiteList["speak-header"] = false;
			whiteList["speak-numeral"] = false;
			whiteList["speak-punctuation"] = false;
			whiteList["speech-rate"] = false;
			whiteList["stress"] = false;
			whiteList["string-set"] = false;
			whiteList["tab-size"] = false;
			whiteList["table-layout"] = false;
			whiteList["text-align"] = true;
			whiteList["text-align-last"] = true;
			whiteList["text-combine-upright"] = true;
			whiteList["text-decoration"] = true;
			whiteList["text-decoration-color"] = true;
			whiteList["text-decoration-line"] = true;
			whiteList["text-decoration-skip"] = true;
			whiteList["text-decoration-style"] = true;
			whiteList["text-emphasis"] = true;
			whiteList["text-emphasis-color"] = true;
			whiteList["text-emphasis-position"] = true;
			whiteList["text-emphasis-style"] = true;
			whiteList["text-height"] = true;
			whiteList["text-indent"] = true;
			whiteList["text-justify"] = true;
			whiteList["text-orientation"] = true;
			whiteList["text-overflow"] = true;
			whiteList["text-shadow"] = true;
			whiteList["text-space-collapse"] = true;
			whiteList["text-transform"] = true;
			whiteList["text-underline-position"] = true;
			whiteList["text-wrap"] = true;
			whiteList["top"] = false;
			whiteList["transform"] = false;
			whiteList["transform-origin"] = false;
			whiteList["transform-style"] = false;
			whiteList["transition"] = false;
			whiteList["transition-delay"] = false;
			whiteList["transition-duration"] = false;
			whiteList["transition-property"] = false;
			whiteList["transition-timing-function"] = false;
			whiteList["unicode-bidi"] = false;
			whiteList["vertical-align"] = false;
			whiteList["visibility"] = false;
			whiteList["voice-balance"] = false;
			whiteList["voice-duration"] = false;
			whiteList["voice-family"] = false;
			whiteList["voice-pitch"] = false;
			whiteList["voice-range"] = false;
			whiteList["voice-rate"] = false;
			whiteList["voice-stress"] = false;
			whiteList["voice-volume"] = false;
			whiteList["volume"] = false;
			whiteList["white-space"] = false;
			whiteList["widows"] = false;
			whiteList["width"] = true;
			whiteList["will-change"] = false;
			whiteList["word-break"] = true;
			whiteList["word-spacing"] = true;
			whiteList["word-wrap"] = true;
			whiteList["wrap-flow"] = false;
			whiteList["wrap-through"] = false;
			whiteList["writing-mode"] = false;
			whiteList["z-index"] = false;
			return whiteList;
		}
		/**
		* 匹配到白名单上的一个属性时
		*
		* @param {String} name
		* @param {String} value
		* @param {Object} options
		* @return {String}
		*/
		function onAttr(name, value, options) {}
		/**
		* 匹配到不在白名单上的一个属性时
		*
		* @param {String} name
		* @param {String} value
		* @param {Object} options
		* @return {String}
		*/
		function onIgnoreAttr(name, value, options) {}
		var REGEXP_URL_JAVASCRIPT = /javascript\s*\:/gim;
		/**
		* 过滤属性值
		*
		* @param {String} name
		* @param {String} value
		* @return {String}
		*/
		function safeAttrValue(name, value) {
			if (REGEXP_URL_JAVASCRIPT.test(value)) return "";
			return value;
		}
		exports.whiteList = getDefaultWhiteList();
		exports.getDefaultWhiteList = getDefaultWhiteList;
		exports.onAttr = onAttr;
		exports.onIgnoreAttr = onIgnoreAttr;
		exports.safeAttrValue = safeAttrValue;
	}));

// ../../node_modules/.pnpm/cssfilter@0.0.10/node_modules/cssfilter/lib/util.js
	var require_util$1 = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		module.exports = {
			indexOf: function(arr, item) {
				var i, j;
				if (Array.prototype.indexOf) return arr.indexOf(item);
				for (i = 0, j = arr.length; i < j; i++) if (arr[i] === item) return i;
				return -1;
			},
			forEach: function(arr, fn, scope) {
				var i, j;
				if (Array.prototype.forEach) return arr.forEach(fn, scope);
				for (i = 0, j = arr.length; i < j; i++) fn.call(scope, arr[i], i, arr);
			},
			trim: function(str) {
				if (String.prototype.trim) return str.trim();
				return str.replace(/(^\s*)|(\s*$)/g, "");
			},
			trimRight: function(str) {
				if (String.prototype.trimRight) return str.trimRight();
				return str.replace(/(\s*$)/g, "");
			}
		};
	}));

// ../../node_modules/.pnpm/cssfilter@0.0.10/node_modules/cssfilter/lib/parser.js
	var require_parser$1 = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		/**
		* cssfilter
		*
		* @author 老雷<leizongmin@gmail.com>
		*/
		var _ = require_util$1();
		/**
		* 解析style
		*
		* @param {String} css
		* @param {Function} onAttr 处理属性的函数
		*   参数格式： function (sourcePosition, position, name, value, source)
		* @return {String}
		*/
		function parseStyle(css, onAttr) {
			css = _.trimRight(css);
			if (css[css.length - 1] !== ";") css += ";";
			var cssLength = css.length;
			var isParenthesisOpen = false;
			var lastPos = 0;
			var i = 0;
			var retCSS = "";
			function addNewAttr() {
				if (!isParenthesisOpen) {
					var source = _.trim(css.slice(lastPos, i));
					var j = source.indexOf(":");
					if (j !== -1) {
						var name = _.trim(source.slice(0, j));
						var value = _.trim(source.slice(j + 1));
						if (name) {
							var ret = onAttr(lastPos, retCSS.length, name, value, source);
							if (ret) retCSS += ret + "; ";
						}
					}
				}
				lastPos = i + 1;
			}
			for (; i < cssLength; i++) {
				var c = css[i];
				if (c === "/" && css[i + 1] === "*") {
					var j = css.indexOf("*/", i + 2);
					if (j === -1) break;
					i = j + 1;
					lastPos = i + 1;
					isParenthesisOpen = false;
				} else if (c === "(") isParenthesisOpen = true;
				else if (c === ")") isParenthesisOpen = false;
				else if (c === ";") {
					if (isParenthesisOpen) {} else addNewAttr();
				} else if (c === "\n") addNewAttr();
			}
			return _.trim(retCSS);
		}
		module.exports = parseStyle;
	}));

// ../../node_modules/.pnpm/cssfilter@0.0.10/node_modules/cssfilter/lib/css.js
	var require_css = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		/**
		* cssfilter
		*
		* @author 老雷<leizongmin@gmail.com>
		*/
		var DEFAULT = require_default$1();
		var parseStyle = require_parser$1();
		require_util$1();
		/**
		* 返回值是否为空
		*
		* @param {Object} obj
		* @return {Boolean}
		*/
		function isNull(obj) {
			return obj === void 0 || obj === null;
		}
		/**
		* 浅拷贝对象
		*
		* @param {Object} obj
		* @return {Object}
		*/
		function shallowCopyObject(obj) {
			var ret = {};
			for (var i in obj) ret[i] = obj[i];
			return ret;
		}
		/**
		* 创建CSS过滤器
		*
		* @param {Object} options
		*   - {Object} whiteList
		*   - {Function} onAttr
		*   - {Function} onIgnoreAttr
		*   - {Function} safeAttrValue
		*/
		function FilterCSS(options) {
			options = shallowCopyObject(options || {});
			options.whiteList = options.whiteList || DEFAULT.whiteList;
			options.onAttr = options.onAttr || DEFAULT.onAttr;
			options.onIgnoreAttr = options.onIgnoreAttr || DEFAULT.onIgnoreAttr;
			options.safeAttrValue = options.safeAttrValue || DEFAULT.safeAttrValue;
			this.options = options;
		}
		FilterCSS.prototype.process = function(css) {
			css = css || "";
			css = css.toString();
			if (!css) return "";
			var options = this.options;
			var whiteList = options.whiteList;
			var onAttr = options.onAttr;
			var onIgnoreAttr = options.onIgnoreAttr;
			var safeAttrValue = options.safeAttrValue;
			return parseStyle(css, function(sourcePosition, position, name, value, source) {
				var check = whiteList[name];
				var isWhite = false;
				if (check === true) isWhite = check;
				else if (typeof check === "function") isWhite = check(value);
				else if (check instanceof RegExp) isWhite = check.test(value);
				if (isWhite !== true) isWhite = false;
				value = safeAttrValue(name, value);
				if (!value) return;
				var opts = {
					position,
					sourcePosition,
					source,
					isWhite
				};
				if (isWhite) {
					var ret = onAttr(name, value, opts);
					if (isNull(ret)) return name + ":" + value;
					else return ret;
				} else {
					var ret = onIgnoreAttr(name, value, opts);
					if (!isNull(ret)) return ret;
				}
			});
		};
		module.exports = FilterCSS;
	}));

// ../../node_modules/.pnpm/cssfilter@0.0.10/node_modules/cssfilter/lib/index.js
	var require_lib$1 = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		/**
		* cssfilter
		*
		* @author 老雷<leizongmin@gmail.com>
		*/
		var DEFAULT = require_default$1();
		var FilterCSS = require_css();
		/**
		* XSS过滤
		*
		* @param {String} css 要过滤的CSS代码
		* @param {Object} options 选项：whiteList, onAttr, onIgnoreAttr
		* @return {String}
		*/
		function filterCSS(html, options) {
			return new FilterCSS(options).process(html);
		}
		exports = module.exports = filterCSS;
		exports.FilterCSS = FilterCSS;
		for (var i in DEFAULT) exports[i] = DEFAULT[i];
		if (typeof window !== "undefined") window.filterCSS = module.exports;
	}));

// ../../node_modules/.pnpm/xss@1.0.17_patch_hash=c255740ccc35e471df9a3ace55ec09e2b54dc3a6f9258354311e30c96ff716bf/node_modules/xss/lib/util.js
	var require_util = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		module.exports = {
			indexOf: function(arr, item) {
				var i, j;
				if (Array.prototype.indexOf) return arr.indexOf(item);
				for (i = 0, j = arr.length; i < j; i++) if (arr[i] === item) return i;
				return -1;
			},
			forEach: function(arr, fn, scope) {
				var i, j;
				if (Array.prototype.forEach) return arr.forEach(fn, scope);
				for (i = 0, j = arr.length; i < j; i++) fn.call(scope, arr[i], i, arr);
			},
			trim: function(str) {
				if (String.prototype.trim) return str.trim();
				return str.replace(/(^\s*)|(\s*$)/g, "");
			},
			spaceIndex: function(str) {
				var match = /\s|\n|\t/.exec(str);
				return match ? match.index : -1;
			}
		};
	}));

// ../../node_modules/.pnpm/xss@1.0.17_patch_hash=c255740ccc35e471df9a3ace55ec09e2b54dc3a6f9258354311e30c96ff716bf/node_modules/xss/lib/default.js
	var require_default = /* @__PURE__ */ __commonJSMin(((exports) => {
		/**
		* default settings
		*
		* @author Zongmin Lei<leizongmin@gmail.com>
		*/
		var FilterCSS = require_lib$1().FilterCSS;
		var getDefaultCSSWhiteList = require_lib$1().getDefaultWhiteList;
		var _ = require_util();
		function getDefaultWhiteList() {
			return {
				a: [
					"target",
					"href",
					"title"
				],
				abbr: ["title"],
				address: [],
				area: [
					"shape",
					"coords",
					"href",
					"alt"
				],
				article: [],
				aside: [],
				audio: [
					"autoplay",
					"controls",
					"crossorigin",
					"loop",
					"muted",
					"preload",
					"src"
				],
				b: [],
				bdi: ["dir"],
				bdo: ["dir"],
				big: [],
				blockquote: ["cite"],
				br: [],
				caption: [],
				center: [],
				cite: [],
				code: [],
				col: [
					"align",
					"valign",
					"span",
					"width"
				],
				colgroup: [
					"align",
					"valign",
					"span",
					"width"
				],
				dd: [],
				del: ["datetime"],
				details: ["open"],
				div: [],
				dl: [],
				dt: [],
				em: [],
				figcaption: [],
				figure: [],
				font: [
					"color",
					"size",
					"face"
				],
				footer: [],
				h1: [],
				h2: [],
				h3: [],
				h4: [],
				h5: [],
				h6: [],
				header: [],
				hr: [],
				i: [],
				img: [
					"src",
					"alt",
					"title",
					"width",
					"height",
					"loading"
				],
				ins: ["datetime"],
				kbd: [],
				li: [],
				mark: [],
				nav: [],
				ol: [],
				p: [],
				pre: [],
				s: [],
				section: [],
				small: [],
				span: [],
				sub: [],
				summary: [],
				sup: [],
				strong: [],
				strike: [],
				table: [
					"width",
					"border",
					"align",
					"valign"
				],
				tbody: ["align", "valign"],
				td: [
					"width",
					"rowspan",
					"colspan",
					"align",
					"valign"
				],
				tfoot: ["align", "valign"],
				th: [
					"width",
					"rowspan",
					"colspan",
					"align",
					"valign"
				],
				thead: ["align", "valign"],
				tr: [
					"rowspan",
					"align",
					"valign"
				],
				tt: [],
				u: [],
				ul: [],
				video: [
					"autoplay",
					"controls",
					"crossorigin",
					"loop",
					"muted",
					"playsinline",
					"poster",
					"preload",
					"src",
					"height",
					"width"
				]
			};
		}
		var defaultCSSFilter = new FilterCSS();
		/**
		* default onTag function
		*
		* @param {String} tag
		* @param {String} html
		* @param {Object} options
		* @return {String}
		*/
		function onTag(tag, html, options) {}
		/**
		* default onIgnoreTag function
		*
		* @param {String} tag
		* @param {String} html
		* @param {Object} options
		* @return {String}
		*/
		function onIgnoreTag(tag, html, options) {}
		/**
		* default onTagAttr function
		*
		* @param {String} tag
		* @param {String} name
		* @param {String} value
		* @return {String}
		*/
		function onTagAttr(tag, name, value) {}
		/**
		* default onIgnoreTagAttr function
		*
		* @param {String} tag
		* @param {String} name
		* @param {String} value
		* @return {String}
		*/
		function onIgnoreTagAttr(tag, name, value) {}
		/**
		* default escapeHtml function
		*
		* @param {String} html
		*/
		function escapeHtml(html) {
			return html.replace(REGEXP_LT, "&lt;").replace(REGEXP_GT, "&gt;");
		}
		/**
		* default safeAttrValue function
		*
		* @param {String} tag
		* @param {String} name
		* @param {String} value
		* @param {Object} cssFilter
		* @return {String}
		*/
		function safeAttrValue(tag, name, value, cssFilter) {
			value = friendlyAttrValue(value);
			if (name === "href" || name === "src") {
				value = _.trim(value);
				if (value === "#") return "#";
				if (!(value.substr(0, 7) === "http://" || value.substr(0, 8) === "https://" || value.substr(0, 7) === "mailto:" || value.substr(0, 4) === "tel:" || value.substr(0, 11) === "data:image/" || value.substr(0, 6) === "ftp://" || value.substr(0, 2) === "./" || value.substr(0, 3) === "../" || value[0] === "#" || value[0] === "/")) return "";
			} else if (name === "action" || name === "formaction") {
				value = _.trim(value);
				if (!/^https?:\/\//i.test(value) && /^[^/?#]*:/.test(value)) return "";
			} else if (name === "background") {
				REGEXP_DEFAULT_ON_TAG_ATTR_4.lastIndex = 0;
				if (REGEXP_DEFAULT_ON_TAG_ATTR_4.test(value)) return "";
			} else if (name === "style") {
				REGEXP_DEFAULT_ON_TAG_ATTR_7.lastIndex = 0;
				if (REGEXP_DEFAULT_ON_TAG_ATTR_7.test(value)) return "";
				REGEXP_DEFAULT_ON_TAG_ATTR_8.lastIndex = 0;
				if (REGEXP_DEFAULT_ON_TAG_ATTR_8.test(value)) {
					REGEXP_DEFAULT_ON_TAG_ATTR_4.lastIndex = 0;
					if (REGEXP_DEFAULT_ON_TAG_ATTR_4.test(value)) return "";
				}
				if (cssFilter !== false) {
					cssFilter = cssFilter || defaultCSSFilter;
					value = cssFilter.process(value);
				}
			}
			value = escapeAttrValue(value);
			return value;
		}
		var REGEXP_LT = /</g;
		var REGEXP_GT = />/g;
		var REGEXP_QUOTE = /"/g;
		var REGEXP_QUOTE_2 = /&quot;/g;
		var REGEXP_ATTR_VALUE_1 = /&#([a-zA-Z0-9]*);?/gim;
		var REGEXP_ATTR_VALUE_COLON = /&colon;?/gim;
		var REGEXP_ATTR_VALUE_NEWLINE = /&newline;?/gim;
		var REGEXP_DEFAULT_ON_TAG_ATTR_4 = /((j\s*a\s*v\s*a|v\s*b|l\s*i\s*v\s*e)\s*s\s*c\s*r\s*i\s*p\s*t\s*|m\s*o\s*c\s*h\s*a):/gi;
		var REGEXP_DEFAULT_ON_TAG_ATTR_7 = /e\s*x\s*p\s*r\s*e\s*s\s*s\s*i\s*o\s*n\s*\(.*/gi;
		var REGEXP_DEFAULT_ON_TAG_ATTR_8 = /u\s*r\s*l\s*\(.*/gi;
		/**
		* escape double quote
		*
		* @param {String} str
		* @return {String} str
		*/
		function escapeQuote(str) {
			return str.replace(REGEXP_QUOTE, "&quot;");
		}
		/**
		* unescape double quote
		*
		* @param {String} str
		* @return {String} str
		*/
		function unescapeQuote(str) {
			return str.replace(REGEXP_QUOTE_2, "\"");
		}
		/**
		* escape html entities
		*
		* @param {String} str
		* @return {String}
		*/
		function escapeHtmlEntities(str) {
			return str.replace(REGEXP_ATTR_VALUE_1, function replaceUnicode(str, code) {
				return code[0] === "x" || code[0] === "X" ? String.fromCharCode(parseInt(code.substr(1), 16)) : String.fromCharCode(parseInt(code, 10));
			});
		}
		/**
		* escape html5 new danger entities
		*
		* @param {String} str
		* @return {String}
		*/
		function escapeDangerHtml5Entities(str) {
			return str.replace(REGEXP_ATTR_VALUE_COLON, ":").replace(REGEXP_ATTR_VALUE_NEWLINE, " ");
		}
		/**
		* clear nonprintable characters
		*
		* @param {String} str
		* @return {String}
		*/
		function clearNonPrintableCharacter(str) {
			var str2 = "";
			for (var i = 0, len = str.length; i < len; i++) str2 += str.charCodeAt(i) < 32 ? " " : str.charAt(i);
			return _.trim(str2);
		}
		/**
		* get friendly attribute value
		*
		* @param {String} str
		* @return {String}
		*/
		function friendlyAttrValue(str) {
			str = unescapeQuote(str);
			str = escapeHtmlEntities(str);
			str = escapeDangerHtml5Entities(str);
			str = clearNonPrintableCharacter(str);
			return str;
		}
		/**
		* unescape attribute value
		*
		* @param {String} str
		* @return {String}
		*/
		function escapeAttrValue(str) {
			str = escapeQuote(str);
			str = escapeHtml(str);
			return str;
		}
		/**
		* `onIgnoreTag` function for removing all the tags that are not in whitelist
		*/
		function onIgnoreTagStripAll() {
			return "";
		}
		/**
		* remove tag body
		* specify a `tags` list, if the tag is not in the `tags` list then process by the specify function (optional)
		*
		* @param {array} tags
		* @param {function} next
		*/
		function StripTagBody(tags, next) {
			if (typeof next !== "function") next = function() {};
			var isRemoveAllTag = !Array.isArray(tags);
			function isRemoveTag(tag) {
				if (isRemoveAllTag) return true;
				return _.indexOf(tags, tag) !== -1;
			}
			var removeList = [];
			var posStart = false;
			return {
				onIgnoreTag: function(tag, html, options) {
					if (isRemoveTag(tag)) {
						if (options.isClosing) {
							var ret = "[/removed]";
							var end = options.position + ret.length;
							removeList.push([posStart !== false ? posStart : options.position, end]);
							posStart = false;
							return ret;
						} else {
							if (!posStart) posStart = options.position;
							return "[removed]";
						}
					} else return next(tag, html, options);
				},
				remove: function(html) {
					var rethtml = "";
					var lastPos = 0;
					_.forEach(removeList, function(pos) {
						rethtml += html.slice(lastPos, pos[0]);
						lastPos = pos[1];
					});
					rethtml += html.slice(lastPos);
					return rethtml;
				}
			};
		}
		/**
		* remove html comments
		*
		* @param {String} html
		* @return {String}
		*/
		function stripCommentTag(html) {
			var retHtml = "";
			var lastPos = 0;
			while (lastPos < html.length) {
				var i = html.indexOf("<!--", lastPos);
				if (i === -1) {
					retHtml += html.slice(lastPos);
					break;
				}
				retHtml += html.slice(lastPos, i);
				var j = html.indexOf("-->", i);
				if (j === -1) break;
				lastPos = j + 3;
			}
			return retHtml;
		}
		/**
		* remove invisible characters
		*
		* @param {String} html
		* @return {String}
		*/
		function stripBlankChar(html) {
			var chars = html.split("");
			chars = chars.filter(function(char) {
				var c = char.charCodeAt(0);
				if (c === 127) return false;
				if (c <= 31) {
					if (c === 10 || c === 13) return true;
					return false;
				}
				return true;
			});
			return chars.join("");
		}
		exports.whiteList = getDefaultWhiteList();
		exports.getDefaultWhiteList = getDefaultWhiteList;
		exports.onTag = onTag;
		exports.onIgnoreTag = onIgnoreTag;
		exports.onTagAttr = onTagAttr;
		exports.onIgnoreTagAttr = onIgnoreTagAttr;
		exports.safeAttrValue = safeAttrValue;
		exports.escapeHtml = escapeHtml;
		exports.escapeQuote = escapeQuote;
		exports.unescapeQuote = unescapeQuote;
		exports.escapeHtmlEntities = escapeHtmlEntities;
		exports.escapeDangerHtml5Entities = escapeDangerHtml5Entities;
		exports.clearNonPrintableCharacter = clearNonPrintableCharacter;
		exports.friendlyAttrValue = friendlyAttrValue;
		exports.escapeAttrValue = escapeAttrValue;
		exports.onIgnoreTagStripAll = onIgnoreTagStripAll;
		exports.StripTagBody = StripTagBody;
		exports.stripCommentTag = stripCommentTag;
		exports.stripBlankChar = stripBlankChar;
		exports.attributeWrapSign = "\"";
		exports.cssFilter = defaultCSSFilter;
		exports.getDefaultCSSWhiteList = getDefaultCSSWhiteList;
	}));

// ../../node_modules/.pnpm/xss@1.0.17_patch_hash=c255740ccc35e471df9a3ace55ec09e2b54dc3a6f9258354311e30c96ff716bf/node_modules/xss/lib/parser.js
	var require_parser = /* @__PURE__ */ __commonJSMin(((exports) => {
		/**
		* Simple HTML Parser
		*
		* @author Zongmin Lei<leizongmin@gmail.com>
		*/
		var _ = require_util();
		/**
		* get tag name
		*
		* @param {String} html e.g. '<a hef="#">'
		* @return {String}
		*/
		function getTagName(html) {
			var i = _.spaceIndex(html);
			var tagName;
			if (i === -1) tagName = html.slice(1, -1);
			else tagName = html.slice(1, i + 1);
			tagName = _.trim(tagName).toLowerCase();
			if (tagName.slice(0, 1) === "/") tagName = tagName.slice(1);
			if (tagName.slice(-1) === "/") tagName = tagName.slice(0, -1);
			return tagName;
		}
		/**
		* is close tag?
		*
		* @param {String} html 如：'<a hef="#">'
		* @return {Boolean}
		*/
		function isClosing(html) {
			return html.slice(0, 2) === "</";
		}
		/**
		* parse input html and returns processed html
		*
		* @param {String} html
		* @param {Function} onTag e.g. function (sourcePosition, position, tag, html, isClosing)
		* @param {Function} escapeHtml
		* @return {String}
		*/
		function parseTag(html, onTag, escapeHtml) {
			"use strict";
			var rethtml = "";
			var lastPos = 0;
			var tagStart = false;
			var quoteStart = false;
			var currentPos = 0;
			var len = html.length;
			var currentTagName = "";
			var currentHtml = "";
			chariterator: for (currentPos = 0; currentPos < len; currentPos++) {
				var c = html.charAt(currentPos);
				if (tagStart === false) {
					if (c === "<") {
						tagStart = currentPos;
						continue;
					}
				} else if (quoteStart === false) {
					if (c === "<") {
						rethtml += escapeHtml(html.slice(lastPos, currentPos));
						tagStart = currentPos;
						lastPos = currentPos;
						continue;
					}
					if (c === ">" || currentPos === len - 1) {
						rethtml += escapeHtml(html.slice(lastPos, tagStart));
						currentHtml = html.slice(tagStart, currentPos + 1);
						currentTagName = getTagName(currentHtml);
						rethtml += onTag(tagStart, rethtml.length, currentTagName, currentHtml, isClosing(currentHtml));
						lastPos = currentPos + 1;
						tagStart = false;
						continue;
					}
					if (c === "\"" || c === "'") {
						var i = 1;
						var ic = html.charAt(currentPos - i);
						while (ic.trim() === "" || ic === "=") {
							if (ic === "=") {
								quoteStart = c;
								continue chariterator;
							}
							ic = html.charAt(currentPos - ++i);
						}
					}
				} else if (c === quoteStart) {
					quoteStart = false;
					continue;
				}
			}
			if (lastPos < len) rethtml += escapeHtml(html.substr(lastPos));
			return rethtml;
		}
		var REGEXP_ILLEGAL_ATTR_NAME = /[^a-zA-Z0-9\\_:.-]/gim;
		/**
		* parse input attributes and returns processed attributes
		*
		* @param {String} html e.g. `href="#" target="_blank"`
		* @param {Function} onAttr e.g. `function (name, value)`
		* @return {String}
		*/
		function parseAttr(html, onAttr) {
			"use strict";
			var lastPos = 0;
			var lastMarkPos = 0;
			var retAttrs = [];
			var whitespaceNormalized = false;
			var tmpName = false;
			var len = html.length;
			function addAttr(name, value) {
				name = _.trim(name);
				name = name.replace(REGEXP_ILLEGAL_ATTR_NAME, "").toLowerCase();
				if (name.length < 1) return;
				var ret = onAttr(name, value || "");
				if (ret) retAttrs.push(ret);
			}
			for (var i = 0; i < len; i++) {
				var c = html.charAt(i);
				var v, j;
				if (tmpName === false && c === "=") {
					tmpName = html.slice(lastPos, i);
					lastPos = i + 1;
					lastMarkPos = html.charAt(lastPos) === "\"" || html.charAt(lastPos) === "'" ? lastPos : findNextQuotationMark(html, i + 1);
					continue;
				}
				if (tmpName !== false) {
					if (i === lastMarkPos) {
						j = html.indexOf(c, i + 1);
						if (j === -1) break;
						else {
							v = _.trim(html.slice(lastMarkPos + 1, j));
							addAttr(tmpName, v);
							tmpName = false;
							i = j;
							lastPos = i + 1;
							continue;
						}
					}
				}
				if (/\s|\n|\t/.test(c)) {
					if (!whitespaceNormalized) {
						html = html.replace(/\s|\n|\t/g, " ");
						whitespaceNormalized = true;
					}
					if (tmpName === false) {
						j = findNextEqual(html, i);
						if (j === -1) {
							v = _.trim(html.slice(lastPos, i));
							addAttr(v);
							tmpName = false;
							lastPos = i + 1;
							continue;
						} else {
							i = j - 1;
							continue;
						}
					} else {
						j = findBeforeEqual(html, i - 1);
						if (j === -1) {
							v = _.trim(html.slice(lastPos, i));
							v = stripQuoteWrap(v);
							addAttr(tmpName, v);
							tmpName = false;
							lastPos = i + 1;
							continue;
						} else continue;
					}
				}
			}
			if (lastPos < html.length) {
				if (tmpName === false) addAttr(html.slice(lastPos));
				else addAttr(tmpName, stripQuoteWrap(_.trim(html.slice(lastPos))));
			}
			return _.trim(retAttrs.join(" "));
		}
		function findNextEqual(str, i) {
			for (; i < str.length; i++) {
				var c = str[i];
				if (c === " ") continue;
				if (c === "=") return i;
				return -1;
			}
		}
		function findNextQuotationMark(str, i) {
			for (; i < str.length; i++) {
				var c = str[i];
				if (c === " ") continue;
				if (c === "'" || c === "\"") return i;
				return -1;
			}
		}
		function findBeforeEqual(str, i) {
			for (; i > 0; i--) {
				var c = str[i];
				if (c === " ") continue;
				if (c === "=") return i;
				return -1;
			}
		}
		function isQuoteWrapString(text) {
			if (text[0] === "\"" && text[text.length - 1] === "\"" || text[0] === "'" && text[text.length - 1] === "'") return true;
			else return false;
		}
		function stripQuoteWrap(text) {
			if (isQuoteWrapString(text)) return text.substr(1, text.length - 2);
			else return text;
		}
		exports.parseTag = parseTag;
		exports.parseAttr = parseAttr;
	}));

// ../../node_modules/.pnpm/xss@1.0.17_patch_hash=c255740ccc35e471df9a3ace55ec09e2b54dc3a6f9258354311e30c96ff716bf/node_modules/xss/lib/xss.js
	var require_xss = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		/**
		* filter xss
		*
		* @author Zongmin Lei<leizongmin@gmail.com>
		*/
		var FilterCSS = require_lib$1().FilterCSS;
		var DEFAULT = require_default();
		var parser = require_parser();
		var parseTag = parser.parseTag;
		var parseAttr = parser.parseAttr;
		var _ = require_util();
		/**
		* returns `true` if the input value is `undefined` or `null`
		*
		* @param {Object} obj
		* @return {Boolean}
		*/
		function isNull(obj) {
			return obj === void 0 || obj === null;
		}
		/**
		* get attributes for a tag
		*
		* @param {String} html
		* @return {Object}
		*   - {String} html
		*   - {Boolean} closing
		*/
		function getAttrs(html) {
			var i = _.spaceIndex(html);
			if (i === -1) return {
				html: "",
				closing: html[html.length - 2] === "/"
			};
			html = _.trim(html.slice(i + 1, -1));
			var isClosing = html[html.length - 1] === "/";
			if (isClosing) html = _.trim(html.slice(0, -1));
			return {
				html,
				closing: isClosing
			};
		}
		/**
		* shallow copy
		*
		* @param {Object} obj
		* @return {Object}
		*/
		function shallowCopyObject(obj) {
			var ret = {};
			for (var i in obj) if (Object.prototype.hasOwnProperty.call(obj, i)) ret[i] = obj[i];
			return ret;
		}
		function keysToLowerCase(obj) {
			var ret = {};
			for (var i in obj) if (Object.prototype.hasOwnProperty.call(obj, i)) {
				if (Array.isArray(obj[i])) ret[i.toLowerCase()] = obj[i].map(function(item) {
					return item.toLowerCase();
				});
				else ret[i.toLowerCase()] = obj[i];
			}
			return ret;
		}
		/**
		* Use a caller-supplied function only when it is an own property.
		* `undefined` and other non-functions fall back to the default.
		* Do not read the option with ||: a missing own property would still
		* resolve to a polluted Object.prototype.
		*
		* @param {Object} options
		* @param {String} key
		* @param {Function} fallback
		* @return {Function}
		*/
		function ownFunction(options, key, fallback) {
			if (Object.prototype.hasOwnProperty.call(options, key) && typeof options[key] === "function") return options[key];
			return fallback;
		}
		/**
		* Read an own option when the caller actually provided a value.
		* null and undefined mean "not set". An own object, including {}, is explicit.
		* Do not read the option with ||: a missing own property would still
		* resolve to a polluted Object.prototype.
		*
		* @param {Object} options
		* @param {String} key
		* @return {*}
		*/
		function ownProvided(options, key) {
			if (!Object.prototype.hasOwnProperty.call(options, key)) return;
			if (options[key] === void 0 || options[key] === null) return;
			return options[key];
		}
		/**
		* FilterXSS class
		*
		* @param {Object} options
		*        whiteList (or allowList), onTag, onTagAttr, onIgnoreTag,
		*        onIgnoreTagAttr, safeAttrValue, escapeHtml
		*        stripIgnoreTagBody, allowCommentTag, stripBlankChar
		*        css{whiteList, onAttr, onIgnoreAttr} `css=false` means don't use `cssfilter`
		*/
		function FilterXSS(options) {
			options = shallowCopyObject(options || {});
			if (Object.prototype.hasOwnProperty.call(options, "stripIgnoreTag") && options.stripIgnoreTag) {
				if (Object.prototype.hasOwnProperty.call(options, "onIgnoreTag") && options.onIgnoreTag) console.error("Notes: cannot use these two options \"stripIgnoreTag\" and \"onIgnoreTag\" at the same time");
				options.onIgnoreTag = DEFAULT.onIgnoreTagStripAll;
			}
			var wl = ownProvided(options, "whiteList");
			if (wl === void 0) wl = ownProvided(options, "allowList");
			if (wl === void 0) options.whiteList = DEFAULT.whiteList;
			else options.whiteList = keysToLowerCase(wl);
			this.attributeWrapSign = Object.prototype.hasOwnProperty.call(options, "singleQuotedAttributeValue") && options.singleQuotedAttributeValue === true ? "'" : DEFAULT.attributeWrapSign;
			options.onTag = ownFunction(options, "onTag", DEFAULT.onTag);
			options.onTagAttr = ownFunction(options, "onTagAttr", DEFAULT.onTagAttr);
			options.onIgnoreTag = ownFunction(options, "onIgnoreTag", DEFAULT.onIgnoreTag);
			options.onIgnoreTagAttr = ownFunction(options, "onIgnoreTagAttr", DEFAULT.onIgnoreTagAttr);
			options.safeAttrValue = ownFunction(options, "safeAttrValue", DEFAULT.safeAttrValue);
			options.escapeHtml = ownFunction(options, "escapeHtml", DEFAULT.escapeHtml);
			this.options = options;
			if (Object.prototype.hasOwnProperty.call(options, "css") && options.css === false) this.cssFilter = false;
			else {
				options.css = Object.prototype.hasOwnProperty.call(options, "css") ? options.css : {};
				this.cssFilter = new FilterCSS(options.css);
			}
		}
		/**
		* start process and returns result
		*
		* @param {String} html
		* @return {String}
		*/
		FilterXSS.prototype.process = function(html) {
			html = html || "";
			html = html.toString();
			if (!html) return "";
			var me = this;
			var options = me.options;
			var whiteList = options.whiteList;
			var onTag = options.onTag;
			var onIgnoreTag = options.onIgnoreTag;
			var onTagAttr = options.onTagAttr;
			var onIgnoreTagAttr = options.onIgnoreTagAttr;
			var safeAttrValue = options.safeAttrValue;
			var escapeHtml = options.escapeHtml;
			var attributeWrapSign = me.attributeWrapSign;
			var cssFilter = me.cssFilter;
			if (options.stripBlankChar) html = DEFAULT.stripBlankChar(html);
			if (!options.allowCommentTag) html = DEFAULT.stripCommentTag(html);
			var stripIgnoreTagBody = false;
			if (options.stripIgnoreTagBody) {
				stripIgnoreTagBody = DEFAULT.StripTagBody(options.stripIgnoreTagBody, onIgnoreTag);
				onIgnoreTag = stripIgnoreTagBody.onIgnoreTag;
			}
			var retHtml = parseTag(html, function(sourcePosition, position, tag, html, isClosing) {
				var info = {
					sourcePosition,
					position,
					isClosing,
					isWhite: Object.prototype.hasOwnProperty.call(whiteList, tag)
				};
				var ret = onTag(tag, html, info);
				if (!isNull(ret)) return ret;
				if (info.isWhite) {
					if (info.isClosing) return "</" + tag + ">";
					var attrs = getAttrs(html);
					var whiteAttrList = whiteList[tag];
					var attrsHtml = parseAttr(attrs.html, function(name, value) {
						var isWhiteAttr = _.indexOf(whiteAttrList, name) !== -1;
						var ret = onTagAttr(tag, name, value, isWhiteAttr);
						if (!isNull(ret)) return ret;
						if (isWhiteAttr) {
							value = safeAttrValue(tag, name, value, cssFilter);
							if (value) return name + "=" + attributeWrapSign + value + attributeWrapSign;
							else return name;
						} else {
							ret = onIgnoreTagAttr(tag, name, value, isWhiteAttr);
							if (!isNull(ret)) return ret;
							return;
						}
					});
					html = "<" + tag;
					if (attrsHtml) html += " " + attrsHtml;
					if (attrs.closing) html += " /";
					html += ">";
					return html;
				} else {
					ret = onIgnoreTag(tag, html, info);
					if (!isNull(ret)) return ret;
					return escapeHtml(html);
				}
			}, escapeHtml);
			if (stripIgnoreTagBody) retHtml = stripIgnoreTagBody.remove(retHtml);
			return retHtml;
		};
		module.exports = FilterXSS;
	}));

// ../../node_modules/.pnpm/xss@1.0.17_patch_hash=c255740ccc35e471df9a3ace55ec09e2b54dc3a6f9258354311e30c96ff716bf/node_modules/xss/lib/index.js
	var require_lib = /* @__PURE__ */ __commonJSMin(((exports, module) => {
		/**
		* xss
		*
		* @author Zongmin Lei<leizongmin@gmail.com>
		*/
		var DEFAULT = require_default();
		var parser = require_parser();
		var FilterXSS = require_xss();
		/**
		* filter xss function
		*
		* @param {String} html
		* @param {Object} options { whiteList, onTag, onTagAttr, onIgnoreTag, onIgnoreTagAttr, safeAttrValue, escapeHtml }
		* @return {String}
		*/
		function filterXSS(html, options) {
			return new FilterXSS(options).process(html);
		}
		/**
		* Filter XSS and return both the sanitized HTML and a list of removed elements.
		* Addresses feature request: https://github.com/leizongmin/js-xss/issues/284
		*
		* @param {String} html    - dirty HTML string to sanitize
		* @param {Object} options - same options as filterXSS()
		* @return {Object} { html: String, removed: Array }
		*
		* Each item in `removed` is one of:
		*   { type: "tag",  tag: "script", html: "<script>",  isClosing: false }
		*   { type: "attr", tag: "a",      attr: "onclick",   value: "evil()" }
		*/
		function filterXSSWithResult(html, options) {
			var removed = [];
			var opts = {};
			if (options) {
				for (var key in options) if (Object.prototype.hasOwnProperty.call(options, key)) opts[key] = options[key];
			}
			var originalOnIgnoreTag = opts.onIgnoreTag;
			var originalOnIgnoreTagAttr = opts.onIgnoreTagAttr;
			opts.onIgnoreTag = function(tag, tagHtml, tagOptions) {
				removed.push({
					type: "tag",
					tag,
					html: tagHtml,
					isClosing: !!(tagOptions && tagOptions.isClosing)
				});
				if (originalOnIgnoreTag) return originalOnIgnoreTag(tag, tagHtml, tagOptions);
			};
			opts.onIgnoreTagAttr = function(tag, name, value, isWhiteAttr) {
				removed.push({
					type: "attr",
					tag,
					attr: name,
					value
				});
				if (originalOnIgnoreTagAttr) return originalOnIgnoreTagAttr(tag, name, value, isWhiteAttr);
			};
			return {
				html: filterXSS(html, opts),
				removed
			};
		}
		exports = module.exports = filterXSS;
		exports.filterXSS = filterXSS;
		exports.filterXSSWithResult = filterXSSWithResult;
		exports.FilterXSS = FilterXSS;
		(function() {
			for (var i in DEFAULT) if (Object.prototype.hasOwnProperty.call(DEFAULT, i)) exports[i] = DEFAULT[i];
			for (var j in parser) if (Object.prototype.hasOwnProperty.call(parser, j)) exports[j] = parser[j];
		})();
		if (typeof window !== "undefined") window.filterXSS = module.exports;
		function isWorkerEnv() {
			return typeof self !== "undefined" && typeof DedicatedWorkerGlobalScope !== "undefined" && self instanceof DedicatedWorkerGlobalScope;
		}
		if (isWorkerEnv()) self.filterXSS = module.exports;
	}));

// ../discourse/app/lib/escape.js
var import_lib = /* @__PURE__ */ __toESM(require_lib());
	var escape_exports = /* @__PURE__ */ __exportAll$1({ default: () => escape$1 });
	const ESCAPE_REPLACEMENTS = {
		"&": "&amp;",
		"<": "&lt;",
		">": "&gt;",
		"\"": "&quot;",
		"'": "&#x27;",
		"`": "&#x60;"
	};
	const BAD_CHARS = /[&<>"'`]/g;
	const POSSIBLE_CHARS = /[&<>"'`]/;
	function escapeChar(chr) {
		return ESCAPE_REPLACEMENTS[chr];
	}
	function escape$1(string) {
		if (string === null) return "";
		else if (!string) return string + "";
		string = "" + string;
		if (!POSSIBLE_CHARS.test(string)) return string;
		return string.replace(BAD_CHARS, escapeChar);
	}

// ../discourse/pretty-text/sanitizer.ts
	var sanitizer_exports = /* @__PURE__ */ __exportAll$1({
		escape: () => escape$1,
		hrefAllowed: () => hrefAllowed,
		isAllowListedAttr: () => isAllowListedAttr,
		sanitize: () => sanitize
	});
	const IFRAME_REGEXP = /<iframe(?![^>]*\s+src\s*=)[^>]*>[\s\S]*?(<\/iframe\s*>|$)/gi;
	const UNSAFE_IFRAME_SRC_REGEXP = /[\t\n\r]|&(?:#|(?!amp;)\w+;)/;
	function attr$1(name, value) {
		if (value) return `${name}="${import_lib.default.escapeAttrValue(value)}"`;
		return name;
	}
	/**
	* Checks whether a link url is safe to keep.
	*
	* Absolute, relative, anchor and `mailto:` urls are allowed, as are urls that
	* match one of the extra matchers.
	*
	* @param href - The url to check.
	* @param extraHrefMatchers - Extra patterns of allowed urls.
	* @returns The url with its single quotes escaped, or `undefined` when it
	*   isn't allowed.
	*/
	function hrefAllowed(href, extraHrefMatchers) {
		href = href.replace(/'/g, "%27");
		if (/^(https?:)?\/\/[\w\.\-]+/i.test(href)) return href;
		if (/^\/[\w\.\-]+/i.test(href)) return href;
		if (/^#[\w\.\-]+/i.test(href)) return href;
		if (/^mailto:[\w\.\-@]+/i.test(href)) return href;
		if (extraHrefMatchers && extraHrefMatchers.length > 0) {
			for (let i = 0; i < extraHrefMatchers.length; i++) if (extraHrefMatchers[i].test(href)) return href;
		}
	}
	function sanitizeMediaSrc(tag, attrName, value, extraHrefMatchers) {
		if (!{
			img: ["src"],
			source: ["src", "srcset"],
			track: ["src"]
		}[tag]?.includes(attrName)) return;
		if (value.startsWith("data:image")) return attr$1(attrName, value);
		if (attrName === "srcset") return attr$1(attrName, value.split(",").map((v) => v.split(" ", 2)).map((src) => {
			const allowedSrc = hrefAllowed(src[0], extraHrefMatchers);
			if (allowedSrc) return src[1] ? `${allowedSrc} ${src[1]}` : allowedSrc;
		}).join(","));
		else return attr$1(attrName, hrefAllowed(value, extraHrefMatchers));
	}
	function testDataAttribute(forTag, name, value) {
		return Object.keys(forTag).find((k) => {
			const nameWithMatcher = `^${k.replace(/\*$/, "\\w+?")}`;
			const validValues = forTag[k];
			return new RegExp(nameWithMatcher).test(name) && (validValues.includes("*") ? true : validValues.includes(value));
		});
	}
	/**
	* Checks whether a tag's allow list rules allow an attribute value.
	*
	* `data-*` attributes are allowed by a `data-*` rule or a matching wildcard
	* rule, except for `data-html-*` ones.
	*
	* @param forTag - The allowed values of each attribute of the tag.
	* @param name - The attribute name.
	* @param value - The attribute value.
	* @returns Whether the attribute is allowed.
	*/
	function isAllowListedAttr(forTag, name, value) {
		const forAttr = forTag[name];
		return !!(forAttr && (forAttr.includes("*") || forAttr.includes(value)) || !name.includes("data-html-") && name.startsWith("data-") && (forTag["data-*"] || testDataAttribute(forTag, name, value)));
	}
	/**
	* Removes the tags and attributes an allow list doesn't allow from HTML.
	*
	* @param text - The HTML to sanitize.
	* @param allowLister - The allow lister with the allowed tags and attributes.
	* @returns The sanitized HTML, or an empty string when there is no HTML.
	*/
	function sanitize(text, allowLister) {
		if (!text) return "";
		text = text.replace(/<([^A-Za-z\/\!]|$)/g, "&lt;$1");
		const allowList = allowLister.getAllowList(), allowedHrefSchemes = allowLister.getAllowedHrefSchemes(), allowedIframes = allowLister.getAllowedIframes();
		let extraHrefMatchers = null;
		if (allowedHrefSchemes && allowedHrefSchemes.length > 0) {
			extraHrefMatchers = [new RegExp("^(" + allowedHrefSchemes.join("|") + ")://[\\w\\.\\-]+", "i")];
			if (allowedHrefSchemes.includes("tel")) extraHrefMatchers.push(/* @__PURE__ */ new RegExp("^tel://\\+?[\\w\\.\\-]+", "i"));
		}
		return (0, import_lib.default)(text, {
			allowList: allowList.tagList,
			stripIgnoreTag: true,
			stripIgnoreTagBody: ["script", "table"],
			onIgnoreTagAttr(tag, name, value) {
				const forTag = allowList.attrList[tag];
				if (forTag) {
					if (isAllowListedAttr(forTag, name, value) || tag === "a" && name === "href" && hrefAllowed(value, extraHrefMatchers) || tag === "iframe" && name === "src" && (() => {
						let decoded;
						try {
							decoded = decodeURIComponent(value);
						} catch {
							return false;
						}
						const iframeUrls = [decoded];
						iframeUrls.push(value);
						return !UNSAFE_IFRAME_SRC_REGEXP.test(value) && !decoded.match(/[\/\\]\.+(?:[\/\\?#]|$)/) && allowedIframes.some((i) => {
							const regex = i.replace(/[.+?^${}()|[\]\\]/g, "\\$&").replace(/\*/g, "[^/?#\\\\]+");
							const allowedIframe = new RegExp(`^${regex}.*$`, "i");
							return iframeUrls.every((iframeUrl) => allowedIframe.test(iframeUrl));
						});
					})()) return attr$1(name, value);
					const sanitizedMediaSrc = sanitizeMediaSrc(tag, name, value, extraHrefMatchers);
					if (sanitizedMediaSrc) return sanitizedMediaSrc;
					if (tag === "iframe" && name === "src") return "";
					if (tag === "video" && name === "autoplay") return "autoplay muted";
					if ([
						"h1",
						"h2",
						"h3",
						"h4",
						"h5",
						"h6"
					].includes(tag) && value.match(/^heading\-\-[a-zA-Z0-9\-\_]+$/)) return attr$1(name, value);
					const custom = allowLister.getCustom();
					for (let i = 0; i < custom.length; i++) {
						const fn = custom[i];
						if (fn(tag, name, value)) return attr$1(name, value);
					}
				}
			}
		}).replace(/\[removed\]/g, "").replace(IFRAME_REGEXP, "").replace(/&(?![#\w]+;)/g, "&amp;").replace(/&#39;/g, "'").replace(/ \/>/g, ">");
	}

// ../discourse/app/lib/get-url.ts
	var get_url_exports = /* @__PURE__ */ __exportAll$1({
		default: () => getURL$1,
		getAbsoluteURL: () => getAbsoluteURL,
		getURLWithCDN: () => getURLWithCDN,
		isAbsoluteURL: () => isAbsoluteURL,
		restoreBaseUri: () => restoreBaseUri,
		samePrefix: () => samePrefix,
		setPrefix: () => setPrefix,
		setupS3CDN: () => setupS3CDN,
		setupURL: () => setupURL,
		withoutPrefix: () => withoutPrefix
	});
	let cdn;
	let baseUrl;
	let baseUri;
	let baseUriMatcher;
	let S3BaseUrl;
	let S3CDN;
	let snapshot;
	/**
	* Prefixes a relative path with the site's base URI. Absolute URLs and paths that
	* already carry the prefix are returned unchanged.
	*
	* @param url - The path or URL. When it is missing, the base URI itself is returned.
	* @returns The prefixed path, or the URL as given.
	*/
	function getURL$1(url) {
		if (baseUri === void 0) setPrefix(document.querySelector("meta[name=\"discourse-base-uri\"]")?.getAttribute("content") || "");
		if (!url) return baseUri === "/" ? "" : baseUri;
		if (url !== "/" && !/^\/[^\/]/.test(url)) return url;
		if (baseUriMatcher.test(url)) return url;
		if (url[0] !== "/") url = "/" + url;
		return baseUri + url;
	}
	/**
	* Like `getURL`, but serves relative paths from the CDN and rewrites S3 URLs to the S3
	* CDN when those are configured.
	*
	* @param url - The path or URL.
	* @returns The resulting URL.
	*/
	function getURLWithCDN(url) {
		url = getURL$1(url);
		if (cdn && /^\/[^\/]/.test(url)) url = cdn + url;
		else if (S3CDN && S3BaseUrl) {
			const normalizedUrl = url.replace(/^https?:/i, "");
			const normalizedBase = S3BaseUrl.replace(/^https?:/i, "");
			if (normalizedUrl.startsWith(normalizedBase)) url = S3CDN + normalizedUrl.substring(normalizedBase.length);
		}
		return url;
	}
	/**
	* Builds an absolute URL on the site's base URL.
	*
	* @param path - The path, with or without the base URI prefix.
	* @returns The absolute URL.
	*/
	function getAbsoluteURL(path) {
		return baseUrl + withoutPrefix(path);
	}
	/**
	* Whether a URL is on the site's base URL.
	*
	* @param url - The URL to check.
	* @returns True when the URL starts with the base URL.
	*/
	function isAbsoluteURL(url) {
		return url.startsWith(baseUrl);
	}
	/**
	* Removes the base URI prefix from a path.
	*
	* @param path - The path.
	* @returns The path without the prefix.
	*/
	function withoutPrefix(path) {
		if (!baseUri) return path;
		else return path.replace(baseUriMatcher, "$1");
	}
	/**
	* Sets the base URI that relative paths are prefixed with.
	*
	* @param configBaseUri - The base URI, such as `"/forum"`, or `""` for none.
	*/
	function setPrefix(configBaseUri) {
		baseUri = configBaseUri;
		baseUriMatcher = new RegExp(`^${baseUri}(/|$)`);
	}
	/**
	* Configures the CDN, base URL and base URI.
	*
	* @param configCdn - The CDN URL, if the site uses one.
	* @param configBaseUrl - The site's base URL.
	* @param configBaseUri - The site's base URI.
	* @param opts - The setup options.
	*/
	function setupURL(configCdn, configBaseUrl, configBaseUri, opts) {
		opts = opts || {};
		cdn = configCdn;
		baseUrl = configBaseUrl;
		setPrefix(configBaseUri);
		if (opts?.snapshot) snapshot = {
			cdn,
			baseUri,
			baseUrl,
			configBaseUrl,
			baseUriMatcher
		};
	}
	/**
	* Restores the values recorded by a setup call with `snapshot: true`. Tests change
	* these values and restore them afterwards.
	*/
	function restoreBaseUri() {
		if (snapshot) {
			cdn = snapshot.cdn;
			baseUri = snapshot.baseUri;
			baseUrl = snapshot.baseUrl;
			baseUriMatcher = snapshot.baseUriMatcher;
			S3BaseUrl = snapshot.S3BaseUrl;
			S3CDN = snapshot.S3CDN;
		}
	}
	/**
	* Configures the S3 base URL and the CDN that serves it.
	*
	* @param configS3BaseUrl - The S3 base URL.
	* @param configS3CDN - The CDN URL for S3 uploads.
	* @param opts - The setup options.
	*/
	function setupS3CDN(configS3BaseUrl, configS3CDN, opts) {
		S3BaseUrl = configS3BaseUrl;
		S3CDN = configS3CDN;
		if (opts?.snapshot) {
			snapshot = snapshot || {};
			snapshot.S3BaseUrl = S3BaseUrl;
			snapshot.S3CDN = S3CDN;
		}
	}
	/**
	* Whether a URL stays inside the site's base URI. It tells navigation on the same host
	* but outside the prefix directory apart, for example from `/forum` to `/about-us`.
	*
	* @param url - A path or a full URL.
	* @returns True when the URL is inside the prefix.
	*/
	function samePrefix(url) {
		if (baseUri === void 0) setPrefix(document.querySelector("meta[name=\"discourse-base-uri\"]")?.getAttribute("content") || "");
		const origin = window.location.origin;
		const cmp = url[0] === "/" ? baseUri || "/" : origin + baseUri || origin;
		return url.startsWith(cmp);
	}

// runtime-state.js
	const runtime = {
		paths: {},
		avatarSizes: void 0
	};

// shims/helpers.js
	var helpers_exports$1 = /* @__PURE__ */ __exportAll$1({ helperContext: () => helperContext });
	function helperContext() {
		return { siteSettings: { avatar_sizes: runtime.avatarSizes } };
	}

// ../discourse/app/lib/object.js
	var object_exports = /* @__PURE__ */ __exportAll$1({
		cloneJSON: () => cloneJSON,
		deepEqual: () => deepEqual,
		deepFreeze: () => deepFreeze,
		deepMerge: () => deepMerge,
		isObject: () => isObject
	});
	function isObject(obj) {
		return obj && typeof obj === "object";
	}
	function deepMerge(...objects) {
		function deepMergeInner(target, source) {
			Object.keys(source).forEach((key) => {
				const targetValue = target[key];
				const sourceValue = source[key];
				if (Array.isArray(targetValue) && Array.isArray(sourceValue)) target[key] = targetValue.concat(sourceValue);
				else if (isObject(targetValue) && isObject(sourceValue)) target[key] = deepMergeInner({ ...targetValue }, sourceValue);
				else target[key] = sourceValue;
			});
			return target;
		}
		if (objects.some((object) => object && !isObject(object))) throw new Error("deepMerge: all values should be of type \"object\"");
		const target = objects.shift();
		let source;
		while (source = objects.shift()) deepMergeInner(target, source || {});
		return target;
	}
	function deepEqual(obj1, obj2) {
		if (obj1 === obj2) return true;
		else if (isObject(obj1) && isObject(obj2)) {
			if (Object.keys(obj1).length !== Object.keys(obj2).length) return false;
			for (let prop in obj1) if (!deepEqual(obj1[prop], obj2[prop])) return false;
			return true;
		} else return false;
	}
	function cloneJSON(obj) {
		return JSON.parse(JSON.stringify(obj));
	}
	function deepFreeze(object) {
		const propNames = Reflect.ownKeys(object);
		for (const name of propNames) {
			const value = object[name];
			if (value && typeof value === "object" || typeof value === "function") deepFreeze(value);
		}
		return Object.freeze(object);
	}

// ../discourse/app/lib/avatar-utils.ts
	var avatar_utils_exports = /* @__PURE__ */ __exportAll$1({
		avatarImg: () => avatarImg,
		avatarUrl: () => avatarUrl,
		getRawAvatarSize: () => getRawAvatarSize,
		getRawSize: () => getRawSize,
		tinyAvatar: () => tinyAvatar,
		translateSize: () => translateSize
	});
	let allowedSizes = null;
	function translateSize(size) {
		switch (size) {
			case "micro": return 12;
			case "tiny": return 24;
			case "small": return 24;
			case "medium": return 48;
			case "large": return 48;
			case "extra_large": return 96;
			case "huge": return 144;
		}
		return size;
	}
	/**
	* Scales a size by the device pixel ratio, rounded to 1x, 2x or 3x.
	*
	* @param size - The size in CSS pixels.
	* @returns The size in device pixels.
	*/
	function getRawSize(size) {
		const pixelRatio = window.devicePixelRatio || 1;
		let rawSize = 1;
		if (pixelRatio > 1.1 && pixelRatio < 2.1) rawSize = 2;
		else if (pixelRatio >= 2.1) rawSize = 3;
		return size * rawSize;
	}
	/**
	* The smallest avatar size the server generates that covers a size, so the
	* request is not redirected.
	*
	* @param size - The size in CSS pixels.
	* @returns One of the `avatar_sizes` site setting values.
	*/
	function getRawAvatarSize(size) {
		allowedSizes ??= helperContext().siteSettings["avatar_sizes"].split("|").map((s) => parseInt(s, 10)).sort((a, b) => a - b);
		size = getRawSize(size);
		for (let i = 0; i < allowedSizes.length; i++) if (allowedSizes[i] >= size) return allowedSizes[i];
		return allowedSizes[allowedSizes.length - 1];
	}
	/**
	* Builds the URL of an avatar image.
	*
	* @param template - The avatar URL template, with a `{size}` placeholder.
	* @param size - The size the avatar is shown at.
	* @param options - The URL options.
	* @returns The URL, or `""` when there is no template.
	*/
	function avatarUrl(template, size, { customGetURL } = {}) {
		if (!template) return "";
		const rawSize = getRawAvatarSize(translateSize(size));
		const templatedPath = template.replace(/\{size\}/g, String(rawSize));
		return (customGetURL || getURLWithCDN)(templatedPath);
	}
	/**
	* Renders an avatar `<img>` tag.
	*
	* @param options - What to render.
	* @param customGetURL - Builds the image URL instead of `getURLWithCDN`.
	* @returns The HTML, or `""` when there is no avatar template.
	*/
	function avatarImg(options, customGetURL) {
		const size = translateSize(options.size);
		const url = avatarUrl(options.avatarTemplate, size, { customGetURL });
		if (!url) return "";
		const classes = "avatar" + (options.extraClasses ? " " + options.extraClasses : "");
		let title = "";
		if (options.title) title = ` title='${escape$1(options.title || "")}'`;
		let loading = "";
		if (options.loading) loading = ` loading='${escape$1(options.loading || "")}'`;
		return `<img alt='${escape$1(options.alt || "")}' width='${size}' height='${size}' src='${url}' class='${classes}'${title}${loading}>`;
	}
	/**
	* Renders a tiny avatar `<img>` tag.
	*
	* @param avatarTemplate - The avatar URL template, with a `{size}` placeholder.
	* @param options - More `avatarImg` options, which can also override the size.
	* @returns The HTML, or `""` when there is no avatar template.
	*/
	function tinyAvatar(avatarTemplate, options) {
		return avatarImg(deepMerge({
			avatarTemplate,
			size: "tiny"
		}, options));
	}

// ../discourse/app/static/markdown-it/features.js
	var features_exports$1 = /* @__PURE__ */ __exportAll$1({ default: () => loadPluginFeatures });
	function loadPluginFeatures() {
		const features = [];
		for (let moduleName of Object.keys(requirejs.entries)) if (moduleName.startsWith("discourse/plugins/")) {
			if (moduleName.includes("/discourse-markdown/") || moduleName.includes("/markdown-it/")) {
				const module = requirejs(moduleName);
				if (module && module.setup) {
					const id = moduleName.split("/").reverse()[0];
					const { setup, priority = 0 } = module;
					features.unshift({
						id,
						setup,
						priority
					});
				}
			}
		}
		return features;
	}

// ../../node_modules/.pnpm/mdurl@2.1.0/node_modules/mdurl/lib/decode.mjs
	const decodeCache = {};
	function getDecodeCache(exclude) {
		let cache = decodeCache[exclude];
		if (cache) return cache;
		cache = decodeCache[exclude] = [];
		for (let i = 0; i < 128; i++) {
			const ch = String.fromCharCode(i);
			cache.push(ch);
		}
		for (let i = 0; i < exclude.length; i++) {
			const ch = exclude.charCodeAt(i);
			cache[ch] = "%" + ("0" + ch.toString(16).toUpperCase()).slice(-2);
		}
		return cache;
	}
	function decode$1(string, exclude) {
		if (typeof exclude !== "string") exclude = decode$1.defaultChars;
		const cache = getDecodeCache(exclude);
		return string.replace(/(%[a-f0-9]{2})+/gi, function(seq) {
			let result = "";
			for (let i = 0, l = seq.length; i < l; i += 3) {
				const b1 = parseInt(seq.slice(i + 1, i + 3), 16);
				if (b1 < 128) {
					result += cache[b1];
					continue;
				}
				if ((b1 & 224) === 192 && i + 3 < l) {
					const b2 = parseInt(seq.slice(i + 4, i + 6), 16);
					if ((b2 & 192) === 128) {
						const chr = b1 << 6 & 1984 | b2 & 63;
						if (chr < 128) result += "��";
						else result += String.fromCharCode(chr);
						i += 3;
						continue;
					}
				}
				if ((b1 & 240) === 224 && i + 6 < l) {
					const b2 = parseInt(seq.slice(i + 4, i + 6), 16);
					const b3 = parseInt(seq.slice(i + 7, i + 9), 16);
					if ((b2 & 192) === 128 && (b3 & 192) === 128) {
						const chr = b1 << 12 & 61440 | b2 << 6 & 4032 | b3 & 63;
						if (chr < 2048 || chr >= 55296 && chr <= 57343) result += "���";
						else result += String.fromCharCode(chr);
						i += 6;
						continue;
					}
				}
				if ((b1 & 248) === 240 && i + 9 < l) {
					const b2 = parseInt(seq.slice(i + 4, i + 6), 16);
					const b3 = parseInt(seq.slice(i + 7, i + 9), 16);
					const b4 = parseInt(seq.slice(i + 10, i + 12), 16);
					if ((b2 & 192) === 128 && (b3 & 192) === 128 && (b4 & 192) === 128) {
						let chr = b1 << 18 & 1835008 | b2 << 12 & 258048 | b3 << 6 & 4032 | b4 & 63;
						if (chr < 65536 || chr > 1114111) result += "����";
						else {
							chr -= 65536;
							result += String.fromCharCode(55296 + (chr >> 10), 56320 + (chr & 1023));
						}
						i += 9;
						continue;
					}
				}
				result += "�";
			}
			return result;
		});
	}
	decode$1.defaultChars = ";/?:@&=+$,#";
	decode$1.componentChars = "";

// ../../node_modules/.pnpm/mdurl@2.1.0/node_modules/mdurl/lib/encode.mjs
	const encodeCache = {};
	function getEncodeCache(exclude) {
		let cache = encodeCache[exclude];
		if (cache) return cache;
		cache = encodeCache[exclude] = [];
		for (let i = 0; i < 128; i++) {
			const ch = String.fromCharCode(i);
			if (/^[0-9a-z]$/i.test(ch)) cache.push(ch);
			else cache.push("%" + ("0" + i.toString(16).toUpperCase()).slice(-2));
		}
		for (let i = 0; i < exclude.length; i++) cache[exclude.charCodeAt(i)] = exclude[i];
		return cache;
	}
	function encode$1(string, exclude, keepEscaped) {
		if (typeof exclude !== "string") {
			keepEscaped = exclude;
			exclude = encode$1.defaultChars;
		}
		if (typeof keepEscaped === "undefined") keepEscaped = true;
		const cache = getEncodeCache(exclude);
		let result = "";
		for (let i = 0, l = string.length; i < l; i++) {
			const code = string.charCodeAt(i);
			if (keepEscaped && code === 37 && i + 2 < l) {
				if (/^[0-9a-f]{2}$/i.test(string.slice(i + 1, i + 3))) {
					result += string.slice(i, i + 3);
					i += 2;
					continue;
				}
			}
			if (code < 128) {
				result += cache[code];
				continue;
			}
			if (code >= 55296 && code <= 57343) {
				if (code >= 55296 && code <= 56319 && i + 1 < l) {
					const nextCode = string.charCodeAt(i + 1);
					if (nextCode >= 56320 && nextCode <= 57343) {
						result += encodeURIComponent(string[i] + string[i + 1]);
						i++;
						continue;
					}
				}
				result += "%EF%BF%BD";
				continue;
			}
			result += encodeURIComponent(string[i]);
		}
		return result;
	}
	encode$1.defaultChars = ";/?:@&=+$,-_.!~*'()#";
	encode$1.componentChars = "-_.!~*'()";

// ../../node_modules/.pnpm/mdurl@2.1.0/node_modules/mdurl/lib/format.mjs
	function format(url) {
		let result = "";
		result += url.protocol || "";
		result += url.slashes ? "//" : "";
		result += url.auth ? url.auth + "@" : "";
		if (url.hostname && url.hostname.indexOf(":") !== -1) result += "[" + url.hostname + "]";
		else result += url.hostname || "";
		result += url.port ? ":" + url.port : "";
		result += url.pathname || "";
		result += url.search || "";
		result += url.hash || "";
		return result;
	}

// ../../node_modules/.pnpm/mdurl@2.1.0/node_modules/mdurl/lib/parse.mjs
	function Url() {
		this.protocol = null;
		this.slashes = null;
		this.auth = null;
		this.port = null;
		this.hostname = null;
		this.hash = null;
		this.search = null;
		this.pathname = null;
	}
	const protocolPattern = /^([a-z0-9.+-]+:)/i;
	const portPattern = /:[0-9]*$/;
	const simplePathPattern = /^(\/\/?(?!\/)[^\?\s]*)(\?[^\s]*)?$/;
	const unwise = [
		"{",
		"}",
		"|",
		"\\",
		"^",
		"`"
	].concat([
		"<",
		">",
		"\"",
		"`",
		" ",
		"\r",
		"\n",
		"	"
	]);
	const autoEscape = ["'"].concat(unwise);
	const nonHostChars = [
		"%",
		"/",
		"?",
		";",
		"#"
	].concat(autoEscape);
	const hostEndingChars = [
		"/",
		"?",
		"#"
	];
	const hostnameMaxLen = 255;
	const hostnamePartPattern = /^[+a-z0-9A-Z_-]{0,63}$/;
	const hostnamePartStart = /^([+a-z0-9A-Z_-]{0,63})(.*)$/;
	const hostlessProtocol = {
		javascript: true,
		"javascript:": true
	};
	const slashedProtocol = {
		http: true,
		https: true,
		ftp: true,
		gopher: true,
		file: true,
		"http:": true,
		"https:": true,
		"ftp:": true,
		"gopher:": true,
		"file:": true
	};
	function urlParse(url, slashesDenoteHost) {
		if (url && url instanceof Url) return url;
		const u = new Url();
		u.parse(url, slashesDenoteHost);
		return u;
	}
	Url.prototype.parse = function(url, slashesDenoteHost) {
		let lowerProto, hec, slashes;
		let rest = url;
		rest = rest.trim();
		if (!slashesDenoteHost && url.split("#").length === 1) {
			const simplePath = simplePathPattern.exec(rest);
			if (simplePath) {
				this.pathname = simplePath[1];
				if (simplePath[2]) this.search = simplePath[2];
				return this;
			}
		}
		let proto = protocolPattern.exec(rest);
		if (proto) {
			proto = proto[0];
			lowerProto = proto.toLowerCase();
			this.protocol = proto;
			rest = rest.substr(proto.length);
		}
		if (slashesDenoteHost || proto || rest.match(/^\/\/[^@\/]+@[^@\/]+/)) {
			slashes = rest.substr(0, 2) === "//";
			if (slashes && !(proto && hostlessProtocol[proto])) {
				rest = rest.substr(2);
				this.slashes = true;
			}
		}
		if (!hostlessProtocol[proto] && (slashes || proto && !slashedProtocol[proto])) {
			let hostEnd = -1;
			for (let i = 0; i < hostEndingChars.length; i++) {
				hec = rest.indexOf(hostEndingChars[i]);
				if (hec !== -1 && (hostEnd === -1 || hec < hostEnd)) hostEnd = hec;
			}
			let auth, atSign;
			if (hostEnd === -1) atSign = rest.lastIndexOf("@");
			else atSign = rest.lastIndexOf("@", hostEnd);
			if (atSign !== -1) {
				auth = rest.slice(0, atSign);
				rest = rest.slice(atSign + 1);
				this.auth = auth;
			}
			hostEnd = -1;
			for (let i = 0; i < nonHostChars.length; i++) {
				hec = rest.indexOf(nonHostChars[i]);
				if (hec !== -1 && (hostEnd === -1 || hec < hostEnd)) hostEnd = hec;
			}
			if (hostEnd === -1) hostEnd = rest.length;
			if (rest[hostEnd - 1] === ":") hostEnd--;
			const host = rest.slice(0, hostEnd);
			rest = rest.slice(hostEnd);
			this.parseHost(host);
			this.hostname = this.hostname || "";
			const ipv6Hostname = this.hostname[0] === "[" && this.hostname[this.hostname.length - 1] === "]";
			if (!ipv6Hostname) {
				const hostparts = this.hostname.split(/\./);
				for (let i = 0, l = hostparts.length; i < l; i++) {
					const part = hostparts[i];
					if (!part) continue;
					if (!part.match(hostnamePartPattern)) {
						let newpart = "";
						for (let j = 0, k = part.length; j < k; j++) if (part.charCodeAt(j) > 127) newpart += "x";
						else newpart += part[j];
						if (!newpart.match(hostnamePartPattern)) {
							const validParts = hostparts.slice(0, i);
							const notHost = hostparts.slice(i + 1);
							const bit = part.match(hostnamePartStart);
							if (bit) {
								validParts.push(bit[1]);
								notHost.unshift(bit[2]);
							}
							if (notHost.length) rest = notHost.join(".") + rest;
							this.hostname = validParts.join(".");
							break;
						}
					}
				}
			}
			if (this.hostname.length > hostnameMaxLen) this.hostname = "";
			if (ipv6Hostname) this.hostname = this.hostname.substr(1, this.hostname.length - 2);
		}
		const hash = rest.indexOf("#");
		if (hash !== -1) {
			this.hash = rest.substr(hash);
			rest = rest.slice(0, hash);
		}
		const qm = rest.indexOf("?");
		if (qm !== -1) {
			this.search = rest.substr(qm);
			rest = rest.slice(0, qm);
		}
		if (rest) this.pathname = rest;
		if (slashedProtocol[lowerProto] && this.hostname && !this.pathname) this.pathname = "";
		return this;
	};
	Url.prototype.parseHost = function(host) {
		let port = portPattern.exec(host);
		if (port) {
			port = port[0];
			if (port !== ":") this.port = port.substr(1);
			host = host.substr(0, host.length - port.length);
		}
		if (host) this.hostname = host;
	};

// ../../node_modules/.pnpm/mdurl@2.1.0/node_modules/mdurl/index.mjs
	var mdurl_exports = /* @__PURE__ */ __exportAll$1({
		decode: () => decode$1,
		encode: () => encode$1,
		format: () => format,
		parse: () => urlParse
	});

// ../../node_modules/.pnpm/uc.micro@3.0.0/node_modules/uc.micro/build/index.mjs
	var build_exports = /* @__PURE__ */ __exportAll$1({
		Any: () => Any,
		Cc: () => Cc,
		Cf: () => Cf,
		P: () => P,
		S: () => S,
		Z: () => Z
	});
	const Any = /[\0-\uD7FF\uE000-\uFFFF]|[\uD800-\uDBFF][\uDC00-\uDFFF]|[\uD800-\uDBFF](?![\uDC00-\uDFFF])|(?:[^\uD800-\uDBFF]|^)[\uDC00-\uDFFF]/;
	const Cc = /[\0-\x1F\x7F-\x9F]/;
	const Cf = /[\xAD\u0600-\u0605\u061C\u06DD\u070F\u0890\u0891\u08E2\u180E\u200B-\u200F\u202A-\u202E\u2060-\u2064\u2066-\u206F\uFEFF\uFFF9-\uFFFB]|\uD804[\uDCBD\uDCCD]|\uD80D[\uDC30-\uDC3F]|\uD82F[\uDCA0-\uDCA3]|\uD834[\uDD73-\uDD7A]|\uDB40[\uDC01\uDC20-\uDC7F]/;
	const P = /[!-#%-\*,-\/:;\?@\[-\]_\{\}\xA1\xA7\xAB\xB6\xB7\xBB\xBF\u037E\u0387\u055A-\u055F\u0589\u058A\u05BE\u05C0\u05C3\u05C6\u05F3\u05F4\u0609\u060A\u060C\u060D\u061B\u061D-\u061F\u066A-\u066D\u06D4\u0700-\u070D\u07F7-\u07F9\u0830-\u083E\u085E\u0964\u0965\u0970\u09FD\u0A76\u0AF0\u0C77\u0C84\u0DF4\u0E4F\u0E5A\u0E5B\u0F04-\u0F12\u0F14\u0F3A-\u0F3D\u0F85\u0FD0-\u0FD4\u0FD9\u0FDA\u104A-\u104F\u10FB\u1360-\u1368\u1400\u166E\u169B\u169C\u16EB-\u16ED\u1735\u1736\u17D4-\u17D6\u17D8-\u17DA\u1800-\u180A\u1944\u1945\u1A1E\u1A1F\u1AA0-\u1AA6\u1AA8-\u1AAD\u1B4E\u1B4F\u1B5A-\u1B60\u1B7D-\u1B7F\u1BFC-\u1BFF\u1C3B-\u1C3F\u1C7E\u1C7F\u1CC0-\u1CC7\u1CD3\u2010-\u2027\u2030-\u2043\u2045-\u2051\u2053-\u205E\u207D\u207E\u208D\u208E\u2308-\u230B\u2329\u232A\u2768-\u2775\u27C5\u27C6\u27E6-\u27EF\u2983-\u2998\u29D8-\u29DB\u29FC\u29FD\u2CF9-\u2CFC\u2CFE\u2CFF\u2D70\u2E00-\u2E2E\u2E30-\u2E4F\u2E52-\u2E5D\u3001-\u3003\u3008-\u3011\u3014-\u301F\u3030\u303D\u30A0\u30FB\uA4FE\uA4FF\uA60D-\uA60F\uA673\uA67E\uA6F2-\uA6F7\uA874-\uA877\uA8CE\uA8CF\uA8F8-\uA8FA\uA8FC\uA92E\uA92F\uA95F\uA9C1-\uA9CD\uA9DE\uA9DF\uAA5C-\uAA5F\uAADE\uAADF\uAAF0\uAAF1\uABEB\uFD3E\uFD3F\uFE10-\uFE19\uFE30-\uFE52\uFE54-\uFE61\uFE63\uFE68\uFE6A\uFE6B\uFF01-\uFF03\uFF05-\uFF0A\uFF0C-\uFF0F\uFF1A\uFF1B\uFF1F\uFF20\uFF3B-\uFF3D\uFF3F\uFF5B\uFF5D\uFF5F-\uFF65]|\uD800[\uDD00-\uDD02\uDF9F\uDFD0]|\uD801\uDD6F|\uD802[\uDC57\uDD1F\uDD3F\uDE50-\uDE58\uDE7F\uDEF0-\uDEF6\uDF39-\uDF3F\uDF99-\uDF9C]|\uD803[\uDD6E\uDEAD\uDED0\uDF55-\uDF59\uDF86-\uDF89]|\uD804[\uDC47-\uDC4D\uDCBB\uDCBC\uDCBE-\uDCC1\uDD40-\uDD43\uDD74\uDD75\uDDC5-\uDDC8\uDDCD\uDDDB\uDDDD-\uDDDF\uDE38-\uDE3D\uDEA9\uDFD4\uDFD5\uDFD7\uDFD8]|\uD805[\uDC4B-\uDC4F\uDC5A\uDC5B\uDC5D\uDCC6\uDDC1-\uDDD7\uDE41-\uDE43\uDE60-\uDE6C\uDEB9\uDF3C-\uDF3E]|\uD806[\uDC3B\uDD44-\uDD46\uDDE2\uDE3F-\uDE46\uDE9A-\uDE9C\uDE9E-\uDEA2\uDF00-\uDF09\uDFE1]|\uD807[\uDC41-\uDC45\uDC70\uDC71\uDEF7\uDEF8\uDF43-\uDF4F\uDFFF]|\uD809[\uDC70-\uDC74]|\uD80B[\uDFF1\uDFF2]|\uD81A[\uDE6E\uDE6F\uDEF5\uDF37-\uDF3B\uDF44]|\uD81B[\uDD6D-\uDD6F\uDE97-\uDE9A\uDFE2]|\uD82F\uDC9F|\uD836[\uDE87-\uDE8B]|\uD839\uDDFF|\uD83A[\uDD5E\uDD5F]/;
	const S = /[\$\+<->\^`\|~\xA2-\xA6\xA8\xA9\xAC\xAE-\xB1\xB4\xB8\xD7\xF7\u02C2-\u02C5\u02D2-\u02DF\u02E5-\u02EB\u02ED\u02EF-\u02FF\u0375\u0384\u0385\u03F6\u0482\u058D-\u058F\u0606-\u0608\u060B\u060E\u060F\u06DE\u06E9\u06FD\u06FE\u07F6\u07FE\u07FF\u0888\u09F2\u09F3\u09FA\u09FB\u0AF1\u0B70\u0BF3-\u0BFA\u0C7F\u0D4F\u0D79\u0E3F\u0F01-\u0F03\u0F13\u0F15-\u0F17\u0F1A-\u0F1F\u0F34\u0F36\u0F38\u0FBE-\u0FC5\u0FC7-\u0FCC\u0FCE\u0FCF\u0FD5-\u0FD8\u109E\u109F\u1390-\u1399\u166D\u17DB\u1940\u19DE-\u19FF\u1B61-\u1B6A\u1B74-\u1B7C\u1FBD\u1FBF-\u1FC1\u1FCD-\u1FCF\u1FDD-\u1FDF\u1FED-\u1FEF\u1FFD\u1FFE\u2044\u2052\u207A-\u207C\u208A-\u208C\u20A0-\u20C1\u2100\u2101\u2103-\u2106\u2108\u2109\u2114\u2116-\u2118\u211E-\u2123\u2125\u2127\u2129\u212E\u213A\u213B\u2140-\u2144\u214A-\u214D\u214F\u218A\u218B\u2190-\u2307\u230C-\u2328\u232B-\u2429\u2440-\u244A\u249C-\u24E9\u2500-\u2767\u2794-\u27C4\u27C7-\u27E5\u27F0-\u2982\u2999-\u29D7\u29DC-\u29FB\u29FE-\u2B73\u2B76-\u2BFF\u2CE5-\u2CEA\u2E50\u2E51\u2E80-\u2E99\u2E9B-\u2EF3\u2F00-\u2FD5\u2FF0-\u2FFF\u3004\u3012\u3013\u3020\u3036\u3037\u303E\u303F\u309B\u309C\u3190\u3191\u3196-\u319F\u31C0-\u31E5\u31EF\u3200-\u321E\u322A-\u3247\u3250\u3260-\u327F\u328A-\u32B0\u32C0-\u33FF\u4DC0-\u4DFF\uA490-\uA4C6\uA700-\uA716\uA720\uA721\uA789\uA78A\uA828-\uA82B\uA836-\uA839\uAA77-\uAA79\uAB5B\uAB6A\uAB6B\uFB29\uFBB2-\uFBD2\uFD40-\uFD4F\uFD90\uFD91\uFDC8-\uFDCF\uFDFC-\uFDFF\uFE62\uFE64-\uFE66\uFE69\uFF04\uFF0B\uFF1C-\uFF1E\uFF3E\uFF40\uFF5C\uFF5E\uFFE0-\uFFE6\uFFE8-\uFFEE\uFFFC\uFFFD]|\uD800[\uDD37-\uDD3F\uDD79-\uDD89\uDD8C-\uDD8E\uDD90-\uDD9C\uDDA0\uDDD0-\uDDFC]|\uD802[\uDC77\uDC78\uDEC8]|\uD803[\uDD8E\uDD8F\uDED1-\uDED8]|\uD805\uDF3F|\uD807[\uDFD5-\uDFF1]|\uD81A[\uDF3C-\uDF3F\uDF45]|\uD82F\uDC9C|\uD833[\uDC00-\uDCEF\uDCFA-\uDCFC\uDD00-\uDEB3\uDEBA-\uDED0\uDEE0-\uDEF0\uDF50-\uDFC3]|\uD834[\uDC00-\uDCF5\uDD00-\uDD26\uDD29-\uDD64\uDD6A-\uDD6C\uDD83\uDD84\uDD8C-\uDDA9\uDDAE-\uDDEA\uDE00-\uDE41\uDE45\uDF00-\uDF56]|\uD835[\uDEC1\uDEDB\uDEFB\uDF15\uDF35\uDF4F\uDF6F\uDF89\uDFA9\uDFC3]|\uD836[\uDC00-\uDDFF\uDE37-\uDE3A\uDE6D-\uDE74\uDE76-\uDE83\uDE85\uDE86]|\uD838[\uDD4F\uDEFF]|\uD83B[\uDCAC\uDCB0\uDD2E\uDEF0\uDEF1]|\uD83C[\uDC00-\uDC2B\uDC30-\uDC93\uDCA0-\uDCAE\uDCB1-\uDCBF\uDCC1-\uDCCF\uDCD1-\uDCF5\uDD0D-\uDDAD\uDDE6-\uDE02\uDE10-\uDE3B\uDE40-\uDE48\uDE50\uDE51\uDE60-\uDE65\uDF00-\uDFFF]|\uD83D[\uDC00-\uDED8\uDEDC-\uDEEC\uDEF0-\uDEFC\uDF00-\uDFD9\uDFE0-\uDFEB\uDFF0]|\uD83E[\uDC00-\uDC0B\uDC10-\uDC47\uDC50-\uDC59\uDC60-\uDC87\uDC90-\uDCAD\uDCB0-\uDCBB\uDCC0\uDCC1\uDCD0-\uDCD8\uDD00-\uDE57\uDE60-\uDE6D\uDE70-\uDE7C\uDE80-\uDE8A\uDE8E-\uDEC6\uDEC8\uDECD-\uDEDC\uDEDF-\uDEEA\uDEEF-\uDEF8\uDF00-\uDF92\uDF94-\uDFEF\uDFFA]/;
	const Z = /[ \xA0\u1680\u2000-\u200A\u2028\u2029\u202F\u205F\u3000]/;

// ../../node_modules/.pnpm/entities@8.1.0/node_modules/entities/dist/decode-codepoint.js
/**
	* C1 Unicode control character reference replacements (code points 128–159).
	* Index i gives the replacement for code point 128+i; 0 means "no replacement".
	*/
	const c1 = [
		8364,
		0,
		8218,
		402,
		8222,
		8230,
		8224,
		8225,
		710,
		8240,
		352,
		8249,
		338,
		0,
		381,
		0,
		0,
		8216,
		8217,
		8220,
		8221,
		8226,
		8211,
		8212,
		732,
		8482,
		353,
		8250,
		339,
		0,
		382,
		376
	];
	/**
	* True for NUL, UTF-16 surrogates, and values past U+10FFFF.
	* @param codePoint Unicode code point to check.
	*/
	function isInvalidCodePoint(codePoint) {
		return codePoint === 0 || codePoint >= 55296 && codePoint <= 57343 || codePoint > 1114111;
	}
	/**
	* Replace the given code point with U+FFFD if it is NUL (0), a surrogate, or
	* outside the valid Unicode range. Code points in the C1 controls range
	* (128–159) are remapped to their Windows-1252 equivalents, following the
	* HTML spec. All other code points are returned unchanged.
	* @param codePoint Unicode code point to convert.
	*/
	function replaceCodePoint(codePoint) {
		if (isInvalidCodePoint(codePoint)) return 65533;
		if (codePoint >= 128 && codePoint <= 159) return c1[codePoint - 128] || codePoint;
		return codePoint;
	}
	/**
	* Convert the code point of a decoded numeric entity to a string, replacing
	* invalid values.
	*
	* Fast path for plain BMP code points: [1..0x7F] and [0xA0..0xD7FF] pass
	* `replaceCodePoint` unchanged (no NUL, C1 remap, surrogate, or out-of-range
	* handling) and fit a single charCode. 0xd760 = 0xD800 (the first surrogate)
	* - 0xA0.
	* @param codePoint Unicode code point to convert.
	*/
	function codePointToString(codePoint) {
		return codePoint - 1 >>> 0 < 127 || codePoint - 160 >>> 0 < 55136 ? String.fromCharCode(codePoint) : String.fromCodePoint(replaceCodePoint(codePoint));
	}

// ../../node_modules/.pnpm/entities@8.1.0/node_modules/entities/dist/internal/decode-shared.js
	const BASE91_INVERSE = /* #__PURE__ */ (() => {
		const table = /* @__PURE__ */ new Uint8Array(127);
		let code = 0;
		for (let char = 33; char <= 126; char++) if (char !== 34 && char !== 36 && char !== 92) table[char] = code++;
		return table;
	})();
	/**
	* Decode a dictionary-encoded trie string back into its Uint16Array.
	*
	* Stream layout (consumed in this order):
	*   1. dict1 atoms — `dict1AtomCount` uint16 values, delta+RLE encoded.
	*   2. dict2 atoms — `atomCount - dict1AtomCount` values, delta+RLE.
	*   3. dict2 ngrams — `ngramCount - (dictSize - dict1AtomCount)` entries,
	*      each a pair of slot codes that resolve to earlier slots.
	*   4. dict1 ngrams — `dictSize - dict1AtomCount` entries, same shape.
	*   5. data — slot codes, each expanding to one or more uint16 values.
	*
	* Codes use a 91-char base (printable ASCII minus `"`, `$`, `\`):
	*   - char1 < dictSize  → 1-char code, slot = char1
	*   - char1 ≥ dictSize  → 2-char code, slot = dictSize + (char1 - dictSize)*91 + char2
	*
	* Slot index → token kind:
	*   [0, A)                  dict1 atoms     (1-char codes)
	*   [A, dictSize)           dict1 ngrams    (1-char codes)
	*   [dictSize, dictSize+D)  dict2 atoms     (2-char codes)
	*   [dictSize+D, end)       dict2 ngrams    (2-char codes)
	*
	* Both atom dicts decode before any ngram, and dict2 ngrams decode before
	* dict1 ngrams. So every ngram entry references slots whose contents are
	* already filled — no forward references to handle.
	*
	* This runs on library import. Flat typed arrays store each slot as either
	* a plain value (`single`, covering every atom) or a range in a shared
	* `pool` (ngrams).
	* @param input Packed trie string.
	* @param resultLength Expected number of uint16 values in the output.
	* @param atomCount Total number of distinct uint16 values in the trie.
	* @param dict1AtomCount Atoms in the 1-char range (`A` above).
	* @param ngramCount Total number of ngram entries (dict1 + dict2).
	* @param dictSize Number of 1-char code slots; the rest of `BASE - dictSize`
	*   first-byte values are 2-char codes.
	*/
	function decodeTrieDict(input, resultLength, atomCount, dict1AtomCount, ngramCount, dictSize) {
		const base = 91;
		const inputLength = input.length;
		const twoCharBias = dictSize * 90;
		let pos = 0;
		/** Read one slot code at `pos` and return its slot index, advancing pos. */
		const readSlotCode = () => {
			const c1 = BASE91_INVERSE[input.charCodeAt(pos++)];
			return c1 < dictSize ? c1 : c1 * base - twoCharBias + BASE91_INVERSE[input.charCodeAt(pos++)];
		};
		const dict2AtomCount = atomCount - dict1AtomCount;
		const slotCount = atomCount + ngramCount;
		const single = new Int32Array(slotCount);
		single.fill(-1, dict1AtomCount, dictSize);
		single.fill(-1, dictSize + dict2AtomCount, slotCount);
		const start = new Int32Array(slotCount);
		const length = new Int32Array(slotCount);
		/**
		* Decode `count` ascending uint16 values from a delta+RLE stream into
		* `single[off..off+count)`.
		*
		*   code < 89   → delta = code
		*   code == 89  → run-length: next char encodes runLength-2; emit `runLength` consecutive +1 values
		*   code == 90, next < 90  → escape: delta = 89 + next * BASE + after-next
		*   code == 90, next == 90 → double-escape: extra char for very large deltas
		* @param count
		* @param off
		*/
		function decodeDelta(count, off) {
			let previous = 0;
			let slot = off;
			const end = off + count;
			while (slot < end) {
				const code = BASE91_INVERSE[input.charCodeAt(pos++)];
				if (code < 89) {
					previous += code;
					single[slot++] = previous;
				} else if (code === 89) {
					let runLength = BASE91_INVERSE[input.charCodeAt(pos++)] + 2;
					while (runLength--) single[slot++] = ++previous;
				} else {
					const next = BASE91_INVERSE[input.charCodeAt(pos++)];
					previous += 89 + (next < 90 ? next * base + BASE91_INVERSE[input.charCodeAt(pos++)] : BASE91_INVERSE[input.charCodeAt(pos++)] * 8281 + BASE91_INVERSE[input.charCodeAt(pos++)] * base + BASE91_INVERSE[input.charCodeAt(pos++)]);
					single[slot++] = previous;
				}
			}
		}
		decodeDelta(dict1AtomCount, 0);
		decodeDelta(dict2AtomCount, dictSize);
		const references = new Int32Array(ngramCount * 2);
		let poolSize = 0;
		let ngramIndex = 0;
		/**
		* Read `count` ngram entries (each = 2 slot-code references) for the slots
		* starting at `startSlot`, recording references and assigning pool ranges.
		* @param count
		* @param startSlot
		*/
		function readNgramReferences(count, startSlot) {
			for (let index = 0; index < count; index++) {
				const slot = startSlot + index;
				const a = readSlotCode();
				const b = readSlotCode();
				references[ngramIndex * 2] = a;
				references[ngramIndex * 2 + 1] = b;
				ngramIndex += 1;
				start[slot] = poolSize;
				const entryLength = (single[a] < 0 ? length[a] : 1) + (single[b] < 0 ? length[b] : 1);
				length[slot] = entryLength;
				poolSize += entryLength;
			}
		}
		readNgramReferences(ngramCount - dictSize + dict1AtomCount, dictSize + dict2AtomCount);
		readNgramReferences(dictSize - dict1AtomCount, dict1AtomCount);
		const pool = new Uint16Array(poolSize);
		let write = 0;
		for (let index = 0; index < ngramIndex; index++) for (let half = 0; half < 2; half++) {
			const source = references[index * 2 + half];
			const value = single[source];
			if (value < 0) {
				let read = start[source];
				const readEnd = read + length[source];
				while (read < readEnd) pool[write++] = pool[read++];
			} else pool[write++] = value;
		}
		const out = new Uint16Array(resultLength);
		let outIndex = 0;
		while (pos < inputLength) {
			let slot = BASE91_INVERSE[input.charCodeAt(pos++)];
			if (slot >= dictSize) slot = slot * base - twoCharBias + BASE91_INVERSE[input.charCodeAt(pos++)];
			const value = single[slot];
			if (value < 0) {
				let read = start[slot];
				const readEnd = read + length[slot];
				while (read < readEnd) out[outIndex++] = pool[read++];
			} else out[outIndex++] = value;
		}
		return out;
	}

// ../../node_modules/.pnpm/entities@8.1.0/node_modules/entities/dist/generated/decode-data-html.js
/** Packed HTML decode trie data. */
	const htmlDecodeTree = /* #__PURE__ */ decodeTrieDict("!}.&u%}'&}*'~!6*)%&,~!J~!J~%L~y<~!R,~~%Lu~~#GD~~#|)1#%}^%}2%+#.##%##%}&%##%'#%##&%#%#'%#&#%#&#'#%%#&#%##%#)%''%&%#%#'%#%%#%%}%%%#%#&(23#%%#&-%0%('1#(##%#'##+%'*.:1}#%#6-+(%'%%#%%%}#L'2351&('%}&/N'(0(/*-%(%%}#'+&T%7.2}#&%&#%#36/5##%&%%#&#%%#))2%%##%&&'0~!#*+&'%1~!%).'3q?&%'1~!.##%6(~!+%%%(Gw'rT~!E#<nA%#jZ~!H%(~!42##~!*31&~!G%U~#)5~#`3~!J~!Z~%]~%Y~%C~!q~!u~#kz~%#~!6'~!D~!U~!?~#T~!c%~!G#'~%7|~!G~!J~!G&~#pb~(Df}#%}*&}#%##%##%##&#-}&'#'&%#.++}%mI,#,@&(}*%}*'%&##&#%##%}&0}#.},U},%}+%}&%}#%##&}B%(}(%}+%)})%##%#&}&%##%&}<%}>%#%&}*%}(%}9%}/%})%}*%}*%}?&}&%}3%}&*#%})%#%#)}#&#-#+*%E%%'%'#%}#*V##&##I}#&&##%&%#&&Qf%%))w/0+&%#(#.%-''''++++7}>%4'',##1,#%#&%##&#'##&#*#9)%&%}#*}%,#+P(%A&%#'&##wSD',9E00#y#@}(+}&%&>~!#~!X}#*}(&&}(&}(,%}%&#+&}#&}I%#%}%)#(},'%#*}4%%#%}(''}#/##(##),%-##%%)#&}(.}&%#&}%%}*&#%},&&}&%}#%*'#%})%}D&}&%}-&}6&#&}-,%}#%})-(~+`~,=?~I9'9%~!,#%})%})%}@%}?%}(~!?~#<~#pP~#BG~#=1#%K+~#?#~%;)~#A~#mF1~#A'~'X%'~#lR~#N~'N~#r~#m#-~#i'?%#'%~#B%##%,%#~#_%#0%~#]732~,w~2+#:&#%&'0%&>%}#>##F+)#%&&#(+_}4&}-%}(&}@&}O7Fdf0@+/v4}&WU##&/0#&'('B#%}.%}'+#%}#%%&#&%#%##+#&#)#6#'#.},%}c%},%#%##%&#&%#&~#>'*-.%##%##%}#%%}%'~#)D1}#%*&~#_%%'(~#S2%'.}#~#=##*'*-%}&'%'##&&~'E%.#&~#M4}%%##&'%#~#O1##%&#'+~#<B%##%%'%+~#;#@%}#&%#&&%#(~#H1}'%'##&&~#?A}&'~#D#%32}'&&&&~#[}'(#%}'~#;C})&}%%#%~#=&%,3}%'(#%%~#^'#&&)#%'~#Y%-~#d-%'~#^%%&#&&&}#~#b~2t*&'~&(~&@~0%~e~3}%*''0})&}+~!9##-}#%-hD*)1fC#%/&/fB#40~!+#)*4~!+~!K'&:~!/*7~!.#~!H~!L':~%x&~!H#~!*~%1~!I#~!+A~#p'~!F~~#-#~,,(~.Z~!V~%;'B'mq-W~!N~%I%#&&#&}#%},%%}'%}+X#%}#&}(%}'%}<%}#%}%%'}'%}:~![)9@~%>~#UA%-%##&~!C%~!-.9:~!1~!-^2/:a~!y,D*J#-5)/4~%23,~#G~!L1~!0X3`~!2+~!!0-~&E~!W~!o,>Y&]~%cZx_&~#O*9#A#'#+I'%#)~!0B*-5A+-((F&*M#)(-7-5+'-3a5Vi~!Y~!?+[)%3),ERHm~!+:D,VG.+)?fB%%*(%)'(#&80%1'8`K8?`+'Z#&O&'H5#*9)A%%5&3))0%39+.*7#()&&*=4@**L)<'_&*+..;(#*+)./&0#3)%')-8(4ixD(&.}%,('aI:,)%,k2231T)I'#/-W7,/'Q#.'Y24+h')37</31&83##&0#),H(?'&?/1##%#&&#%''-%&&&#(&''&#.-'%#%%(,')*'&#&#'##%(%(#%('#&##%%%%('%#%#%%#%#&%##h>w+v<ayvyvcg.uuhKr}g/v|g>u9i[~>g5uI~=RvdwEg;v/g;uk!!TTSx]@RT!U!#!@VBRUU!'UTe-d0c`e&gSdicedFcrdTaqb.kYcAohdYd@a3e+d}dMdtd.aJ#bqcK`dle/e.e'dwdPdodddjbEb}ogd^ofdpduc6j?l%d{drdqc)d7bacOdQ%T#Y)X.sR[yH>6Vyv3[xwLu>vo'!*.[yBacahoj>6Rew3[xqdZa#!a&#^(X-[yG>6Vyu3[xvg3sEr|g.u/Ri9db0T#^(Xa)!-[y;>6Vylg4wKs{JwNZt3@3r=c4Z([xlg;wKt!cpq's@v7A'*a(a+!-a#[y<3Dt?3Dt'>6Vym3[xmg9rxsNJwLZt4~?r?db1T#`-!(Xa,!0[yS>6Vz%NuQs.g4wKtnJwNZtS@3r>c4Z([y%g;wKtrdga8!a(!#&T*Y-Xa#!a0<or[yc3Dtq>6Vz43[y3JwNZtf@3s!Ju}!%Dti:pm3c_%X#tjB5pkd6q!r]u?voC'*-a.a2!0a&a+[yI3DtI3Ds~3DtH>6Vyw3[xx;:s#~<5pKJwNZtE@3r~d`a)!a2T#a.(!+U.X1[yT3Dt`3Dtv>6Vz&3[y&g9rxwzcxstPu.<rAJwLZtT~?r@dZa%!a.&^*Za(/Reu[ya>6Vz23[y1g3sEr}wkg{NuQRg{ci(U#5@b`~,cg#U(2WnH5wugcRh7dX#T(Y,a'Ta!!a,[yZ<]mj>6Vz,3[y+Pv#5ReZKu+=,%!H}7ABwkaS?Rh:BcW(X#<]mrj:ubv/ARekdg%!(!a.*Ta(Y.X1!#sP>Rl*Dt6[y>>6Vyo3Wf*jOvuumvuRgRJuq*!:9<B@bX~3jVv&v@s@5Re[d/rQt{uAvo&a&a*)a2!,0Wf!3Dt0=Bs'>6Re}3[xy~<5s%JwJZt1~Gs)c;&!#2sJkNuXvzq7rxu,Re8dka4!a8(aEZ+a@Y.X1Xa)[yd=Bs(3DtP>6Vz53[y4cX#X&Re:avRe9~<5s&JwJZtQ~Gs*i^rzvdRg+Jv{%!2sbB@bX}kdga,!Za?&^*T1/!a'Dt+[y6>6Vyf3Wf%g/u;s4hGu6?Rh-JvZ,!c%#&RoX54Rivj7uyvf8RgTKvZB%*!2sGh<vu5Rgq<=C::9bb~#dZ#T&Ta6Y.X*Dt>[y93Wf)coZ(T,6VyifluvRgC@95@B@bX~/hFu34cC#T,k/unq8w8Q5RkUklwQuzunq8w8Q5Rk8d/rJu?v8w9)-&!a0a;a&aIWejg3sEr/h1s<DtDJvyZqY5aws3Jvy!&Wei~Hr1:au5@Bag>23E~5c:Z&bX};kKv?w&unuVu5Rjc;>bs)#~@:Rh.=ay<a]C;b`}Vd6s/t{uAvoaxa()!a,a7%-a#a2Dt,[yF2Wo[>6Vyt3[xuNuPRi&NuPwpi#RoWh?vf8Ri%Jv]!%Ri:KvxD!.'2WeAjZu`q9rxu,Re7woeAg-unLq(qA_/*2Wg_g3u5q^9:4E}/jTrxrzv=Wkkd~0UX#^^Xa-a1a5T&a=U1a'*aEa]!a*aPaA-adok[y54Rn>;:p3~Dp5g9rpsFNvZqjg3uJp4~<5p0Pw;5qlJwNZt*@3p1Pw:5p/Ou!5p2JvG'!6Vye=<qnJvh_[xhg3v,Rh3kOwOw-sDuev/Re^dha[a%!%!a+#Ta7)-5TaCaO!aka!a)sf[yb2>Rl!9ARiq5E}Qg=ucRkBE|oJrJ_@Wk~@Wk{JrJ_@Wk|@WkyJrJ_@Wk}@WkzJvO_[y2g-vMRmiKuYC!)&>Ri;>Ri<@3RkNc](X#@9Rk=g5vuRmhKvDB!+'=]meg3u4Rmgd)#Y'Vz3CARmfd`a+!%T'!+#Ta1Ta6TaM-sTDt9[yA9sYd'%Y#s[[xpj:ueunaXRgEjRq,v-vuqdd2'`#6Rev<32@5>:2<E}5xIo9a*X#Y(;5RePJvD_g>vyRgNj8w)v8<wggs:RgXiZt|vjx,hSq3ah!-(~@:Ro/Ou!5RhWj^v(pyw8unRhUdx-UY#^Ua.a3a70!)%UX1TaDa)'omRiRRhE[y:3Dsz=Br,>6Vyj3[xkg6ruwjcqsrPw;5r*Ku]D'Zt-@3r(~?r.i[vwv]dU1a--U#`a4(g/vsRhPOu!5RhLj:rmu9Wo!~@:wdh@g/vsRiTjXuvvNr}:RhBj^v(pyw8unRn]dz1UYa'a+^Y(!aETZalaRY.Ta?a4[yDJw1!#qLsW>6Vyrfzq-pLflpwRe|Js>%!Dt@3Dt&Jvy_[xs~HrnjMuwpsw'RecKu+D#'!t<~Grl~?rjg5u-x,gwp{ah!-(~@:Rg~Ou!5Rh'jXuvvNr}:Rh#cW#X/c;&!#2sLi[v7u7RgpJv)(!iLrxu,Re6j7v@s@5Se[e7d`aW!Za(a`T.a#!a3!&aDa-!9)Dt_=6s+3[x~~DR|h~DS6avhGun5RkZj3w)v-]mkKunB!&*]kb97R|i<ARk<c:Z(6Vy}Juh'!wziMRoS:F|vkLuauJv5vtvQRh1d='T+Y#VyO~DR|jcF#T'7R|g97R|kJv3'!ay<Rj,Jvh&!:ReXcsa6*a+#a#_aIRf9aLRf?c,Z&Rf5Rf7c.Z&Rf;Rf>cQ#%T'p-Rf8Rf=ct#%'(*!,p,Rf4p+Rf6Rf:Rf<d~'Ua%U*^UYa(!a,-!#a4YaTalaEX0a8a<Weo3Dt/3Dsx=Br93Wen~Dr;~<5p<JwNZt2@3p=Pw:5p;Ou!5r3c7&!#:p>3Ds}KvGB)_6Vyk2sM=<r7x'eovA(!hFu1ARf}cV#X&@r5j6rvwQa^Rf3c=Za'wkghJv__g;unRggA53B9=b^}%j6uduo5Jq;!(hIv%2Re`Ou4ARe_e%a#^^^Xa&!a*a2!&a6YaP!*ad!#a:aE/5Rn?[y@>6Vyp;:pE~DrY~<5pBJwNZt8@3pCh=rt3rWPw:5pAJup_[xoNuPpF9c!#'45pD5ARn)d8#X'X*3@rU72s]h>v<<sSjJpqvewOJq/(!hNw'5ReBk0s2u3w/w'5ReE5@Jq.!a+JQ!&WeU23d(#Y&RjG5]jBk!u7w&u0udARjEe#+^^^Ub#!a2/a`Z(agT1!a-a;|@TaG!aS[yV=Re~fow'RguNuPRe?bz#'>RoUWeL>:Cbb|?JwPZtVg6ruRmzJvD'!6Vz(g/vmRh~Jvy_[y(g9voRgyx*cy(#2>Ri2B9b]~9kIw9u7rluJu3Rg]dI#a%UY'@=p%CAx.gQZ&RhwwygtRm{x5g_Z'+ABqR9Woa=Bp&dV#^*Xa'!&@o{g4v]Rk;Jv{!%Rk[wkkiA5RkiwwfUB=x,fUuqC&*!>RfTg8v0RfV~ARfSd;rJsAuAv9wR'ae+/aO!a@aza/a#[yQ@Wg!2Wemg3sEr0JvB_g>uvReWg2v+Re=KupB_+[y!2AbY~-~Hr2AJwD!(h<~El>h<~El?Kun@+_:9b`}Kg-v/Ri3g;vtwyk_9]k_d=&T#*U.6qh@Ab`|K9:H|CJv[!&3Dtex'fDwC%!Rf[9WlMd[(^X,!a%Z06Vz!@WgBg=v~Rgvg,QRe@awd,#Y+jTv|Q~EfWj]uNr|~FRfXdy#Y&^Ua%!aO.!(a)Ua;=!a@aKap!a-,a!Ta]a[rSa]p?[y82sK=Bq~;:p:~<5p8Pw:5p7d'#Y'Wf(;RnRi[u4w&RgJJvG'!6Vyh=<r#ijuuv/sIKuYD'ZtG@3p9~Gr&d2#`(g<vtRgFj`u5w&rqpxRf2CJuY!+:wfnTOu!5Rg}jNs1ucv&RfwJvA!&3@q|BDcC#T,k/unq8w8Q5RkTklwQuzunq8w8Q5Rk9dga#!a'!a=#a0!:+Tb*b@aO.a4!aba8aFJv^}?!VyR~Dr<g;u%Rn.~<5p[x'e`wNZtR@3p]Pw:5pZhNvjBp.woe_g5u-r4JwF!%DtO3:ooc7&!#:p^3DtpLuGw(!+%)Dtk6Vz#2sd=<r8d'#Y([y#<x3gJt`w@!)%}MRiowzikRij=]ilxAf3,U(#B2Rf#g0v-Rm[ck{`U#]giKv3>)!&6Ri154s,KuGB_%@r68r:dJ|t`#X(9<E|u2@H|rx3gJu?w'!+'1Nu7Reg4=H~+9<wxgY95Rm]xLggZ-`(X}U2:Ri4h<uOawRmsJv__5@bb{jbV~3dka#a'a]!,#a+U=a>b6a3b%!/aKa/)!arwve^VyJ;:pR~DpTg3uJpS~<5pOPw;5qmPw:5pNOu!5pQJvG'!6Vyx=<qoJvA!{~Jup!%@qk7Rn/KvyD!}''[xz;>wkh'?Rh,x8gyt`w5D!&),(SgyccRgztJ@3pPB5p#d'(Y#<]mmifubw&RgoJvE&!82s^JvF&!8Rf,ADb]~;x=h'rNu]vK!,%'*0RnORh)4Rh*AqQg-vaRnNg;wHwkh'ba~4cE#Ta*x3gctyw@'!+%RnFRnD<4Rn@hFvK5RnCxWg[#`&a0Ua()`1Rm75Rg[c]%X#qi8Rg^NvdRj>BwzgZauwji7Rm6A4wgg]d1#&(*,.0a#Rm;Rm<Rm=Rm>Rm?Rm@RmARmBe%#^^^Xaea?aC/b+(,!a+a#!a/!>a&Ta<aKbD!2wphBRnk[yPw}hE|.=Br-3Dtm>6Vy~g6urRf.x,hPrNav!%'RnqRo%Ro#Nu;q[Pw;5r+JwNZtM@3r)d'#Y'Weh;xChL#`&RnmRnoKu}>%(!Rne~Bs-;2wjcussJv+'!aYSO}6@B<5?ba~8LrNvj!.%*ROwungw~ng~:9;Ri^>wtnig;wHRnixDh@|(UZ.x1h@|)!#:2<H|*xHn]#-UX'3Ro)z=iT}6ARns=Bwsn_wpnaRncw]aR(#UXa&Ua*a/=]iPd'#Y&Ro'WnXf{QRm2hNvj]nZd`'T~&1`{|`#9b]{}c:'!#Wl{>@=be}]?cl{{U#:5Abb}Jds#^YaF!a*b4a#a3aPa>&Tb!bH!*a_!Eau?/a&RjY<]gj>6Vz*;:pe~DrZg,QRj1JwNZtX@wihspcJvZ&!VyX9WmOJu|!|N2WmHJvh&!]ht~Bpbcn&T(!#RmQ<s7Nu;padH#X'`+WmJ@>RmKCARhnKup=!)&Wf+:RhqNuPpf9c!#'45pd5AwghpARn(Ls@w!%,)!RmP@Wfe<E|IJva!&WmNg8vsRmLd`*.`#Y'Xa!axRn*]hrA8Rhug5s@rXg8u!RmMd8#X'X*3@rV72smdI*#UY&RmICARho~GsgxVgd)Ta'U-Y&Xa!T#RnEWnA@Wffg1uDRi0hFvK5RnBxGnG&#`%owp)@wsf+bX}Ze-*1!a*^^^Ua|!#a.aq&Ya2!a>.a6!a:aO`aJDtL[y`@Wg#>6Vz12@wzoYRoZNuPRi!NuPRhzg=ucRi,@=b`{Yg=ucRi-ACJvB!&Sh[ebSh]ebi`wUuFRm4Jw2_[y0JvB!.<Ju(!&SoG}6Shd}6<Ju(!&SoH}6She}6Kur@._g5vHRieJvx!{L2G{Kx6gd'T#?Rh82Wi5cZ#X(g1w)Rm5dW-Y(Ta#!a)!#aYa=wnfE=su2>>bU{0j9udv:<svj8uQv-7RgHdE%#^'sq9sp=>Bb_{TJv`!&g/r|snj6v(us5d,#Y(56H}[978H}]Jw5!&g1rushJvB!+j;v{u5?zDhd}6}bj;v{u5?zDhe}6}ce*#`(^^^a[aea!=!a6a*aoXb1a.!aAbL!b>,b'aL!aV@Wf|2Wlg3[y/JwNZt^@3piPw:5pgJunZou3@rsJva&!Vy_g<v~Rm#JvG'!6Vz0=<r{Ju{%!:pj@WfsiXuJu3Rm:JvZ&!WfA~Bph@c4Z&Dtwax5rubx(#:awRk1@d,#Y&RfjRfid1#,Y(@Wfp2Wlrg5s@ryKu[@!,'=]ig9wlk?Rk>g5u-rqJvy'!@9RkQcH(T#=>Ri~@<wkj(Wj(KuZB*!&<7rw@9RkRcH(T#=>Ri}@<wkj)Wj)dg(Ta2Xa9X#`-!a*CARhg@@=I}d9x;c~#X%so=<sj>2@@=aybb}XjWv0Q~EfEj3vLv;<d,#Y(56H}`978H}_dgaPaFa'a/!#a3Y0a_a;a|!1(a7-[yE3[xt;:pJNvZrrg3uJrvJwNZt=@3pIh=rt3rxPw:5pGOu!5rpJvG'!6Vys=<rz@c4Z&Dt(ax5rtJvZ!&~BpH@wsfNg-vaRlNci*U#=<wei<F}a5@Jq.!a*JQ!%@qZ23d(#Y&RjH5]jCk!u7w&u0udARjFd/prq=tyvpaEa(a:.!a1aZ(@@=I}:9wpd%=<sX55w_h}@@=I{t=ay<aU@@=I}T=ay<2@@=I})?C9:9au@9Cb]}DP~=x-fAZ(2Wl1=ay<aU@@=I}>5@d##Y+jTv|vV~EfFj]uNpn~FRfGdgaK!Z2&!a8a-Tb({E!acTbM*!a(DtY[yYd'%Y#sl[y*hHvh>Re5x2c{Z}.j4uCvcawRiMd+#X+_x&d!},<5RkX;2Hzw@x,gavfB-!{CcF&T#Roe;RodwWbBg5urRgaKvHC*_6Vz+<4opieuew&Rmq@d]&Y)X,T#X0Rh}<BqP=4qS9:ReMg/ujReNJw0!/<Jui%!bd{kawwnemRelAxUa?a3#*.&UX(Ya+a/RhvRnQ<o}9Wmtd-#Y&RgSRmw9;Rmxay=Rmyg-vaRmuxEhSrNu,v-voC!%(aR.a(a7+1Ro1>Ro5CE{A9b]{@;5x#eO{:g;urRi+KrNA!%(Ro3>Ro79;Ri_Ku@>{;&!x%gX|{KunA_+g5QRj/g3u5Rj#g>uERj%wio/xRhS&!,!#^1U}wba{8>>@=be}qC@:D5ba{7Ku+A&!}x?ba}t>>@=be}se(aA^^^Uat!b0#{pa+awUazbGa#aLb9bgaWac'a5TbS=Br!d1#`%scp_Jvl!#rT>Re0JvX&!VyN=H{Fcm#U&:pY=ReaJv2&!]h0=]nUJvG'!6Vy|=<r%JrM_=]h2@Wlud'#)U'Wf'b]{i=]h/Jvh!&~BpWg=v]RnMx+ny#'Nu;pVwjnu=]nwxJnx,T#`&Reqwjnt=]nvieu9vrRjLLuYwP(#+!th@wih5pX~Gr'g5v/Rh4KunA'!-CARnP@wwiN:Rm_9x'cvw>!|l=<saKvAA!0&3@q}>w^e1bp#&Re2Re3BDx7gH#T|f5H|eKuZ>!%(:qNAH{]Jv6!+3B2B9=b^{X<5<B92:E{ZLvhwA(a;a%!igQuyRmad+#Y}m@3Rh5d8#X'X*:AqUAHzmaxwbh<aXRnVcF}RT#Nw&cj#U(BWnug/vsRntdka)(a3+.Zb7aYYan1!bVa@Xa}[y^@b[{G=H{+hFu73Rj&Pv#5ReQcK%T#sig1v{Rj'Ku+D#'!t]~Grm~?rkKuMB!01d5#`'Vy.ta3Dtu~Hroc8#'{^45s85AwZbP&!#Rn!wghxWn#KvEA!)&2RlA2RlBx:h|#(T,=]j09Wobz>x]z/@awRoTd+#Y(az]hFhCrm4d,#Y+jTv|Q~EfMj]uNr|~FRfOdCa!Xa9_X#@<plJvf!%b`{(9;Rgwc;.!#2x7cw#T|UDb]|T5Ju={(!=@E{&Jv)&!Ab`{'awJvf!~*>>@=be{#KuY>!+&4Ezyi[ugv&RjIdea+T)#UXa&T-T&a!Rh9auRmW=]kLg5vuRn+g3u4Rn-Ow6ARn,hHus5xNk?#UX(U~)/g8v0RkD~AwkkF?Ri.OuNBwkkA?Ri/d|a2`a*^UYa.!aBTZaTa'Xa;!(!2!-a#b2[yC>6Vyq3[xr2Wi?g1rusVh%s?DtF~<5rbJs;%!DtBfswKtCj[uvuSsEu3RgVx3o:u+wN'*Zt;@3rd~Grh~?rfg8w)Lq)qE&-a%!>bI|`jWv0vV~EfCjTv|vV~Ef@j]uNpn~FRfBcK#T']gWNu7x,k7q4ai(0!hHv8<RhmkMu9vrsBuev/RhlCJvB!,g<v{wchh~@:Rhji[vrv{wchi~@:RhkdS&a5UY#Ta!RgPwwiI5BwciI~@:Rh`x'iJvj'!5]iJPu8Bwch]~@:Rhach)U#h3rp]gLh@t|Ax,hTq3ah!-(~@:Ro0Ou!5RhXj^v(pyw8unRhVd|)`,^UYas!a?/a2Z'a^Ta{Tb7Ta(a#!a,Wf&9sZ3DtAadamov=Bqt3[xig8vsRm~>waiL2b`{QJv*_Ouv2qgj<v]v2BqfdR'X*X#Y-@3qr~Gqv~?p6hHv-]glPup5Lq+q?_%*b_{qF{n9b^{rOu4ARhpKvCD!+&~Bqp:5Dbb}nwoiKl&unuTuBv]v+ueunaXRf0=Jvh!0nKufu8v1w&w7q%w&uHrz:Rgnj5w,uxDJq/(!hNw'5ReCk0s2u3w/w'5ReFd>Za&!*UaA=<wkgsRnSJv^!%Refifw3vyRgOKu_B'!,<]gkiiu:w&Rh<=C@a^<B57@2F{[<B5@aW:=3away9A5aW=<B=C@a^<B57@2F{Ie-#`(^^^bCara.b8aza6!/bZ,!adTbnTbOb+aFaS!aAT9@Wf~2Wli3Dtl2@d,#Y&RfnRfmJwJZtN~GqyJva&!VyMg<v~Rm%iXuJu3Rm9Jv[_=]ih9wlkDRkCd1#`(@Wg>2Wls3cH#T(@<Rj*=>Ri|b~'#23s9h<~El.d'#Y&Dtxi^rzvdRl#d*#U%(o|B2s`hJwSaxRmDKv4B&!1:Rmdd5#`'Vx}to~Hq{x'f1v3(!BA5ba|bJv_&!Wfug1v]ReIdO+U/Y#&G}-8wze=Rh{g1v]ReHg/uQRf/by#)ibQwERl/cH#T(@<Rj+=>Ri{cNu+vlax-!(#a0qa9<Rii2;;bU{H;x<i=&X#Rk`<4wwi=C9H~8xAI(Y#<azRi@45wXI<B9;5bb~7dL(X#Xa(+!aL6Vy{g5QqOau:5au2@ay547EzbxOcU(UX-T#Ta#:Cbb|A?wjh/b_|SOw6ARgtihr}u7Rhy<d1#T)X1@@=I|~=ay<2@@=aybb}Sj3vLv;<d,#Y(56H}A978H}@dGpvs@uAu`vcw9*!aFa+ai%(b!aXa8.a?a[ozWey=sU2@G}Nch&U#Rf_WexKu+D#'!t:~Gr`~?r^j]uNr|~FRg*j^psurwJt|RmcKv)@&!)7Rkv~Br[@wxfO:Rl3co#U'6Rezj_q#vIuavjRltwzeyh@vr5JqD0!>aY?C9:9au@9Cb]}9cl#U*5;5<H||jbuus1ucv&Rfvg1v~d/pppzqFr^a--a~!aMat1(hFv;Wiz@@=Izoj5uuv-7Rix~Cw`fk2WlVcZ#X,k)u3vWs@u2]ktg;wEx'fBq(_2Wg/jTv|vV~EfoJv]!15x'hzqG!(P~EfU~CRl_j6v(us5x4i-#T(2WmZ?C2F|d>Kq<aj1!*jTqIsBv=Wl`~Cw`fi2WlWj`v0u*~>RlR=c>Z,k#u3vWs@u2]kr<c1Z+jTqIsBv=Wla~Cw`fm2WlXdmb3!a{(arZa`bkTa%TbQTa-a9+c'!aM!/[yL=Bqug.w'RifhFvyDRj.g>vgwyk^9]k^Jv3_@WfbAARkhJw2_[x|JvB_wkoIRoKwkoJRoLd'(Y#<]gm=<9<H|yd'%_X#skDtb3awwqkgNulRkgdB#^',9:p'hJwSaxRmEBwVb8@4=H|qLu+w50&!)@3qs~?pU>Awwn;;Rn=c:Z'ARn<=<qwKvC@!/&~BqqJv6!&]eVb^z^xRge'/a%+^`#Sge}6<4Rn3=]n0Pw2>Rn8Jw0!&>Rn:>Rn6cY#a7+!a&=<wkaNw~h3z_c5Z{=wjh#=]nLKv^D!&)Vyz=bW|swYb<WetcG#T(2wxa@qVx@gD#Y&b^|V5JwG&!5bb|pg/w&RgD@x=kHs=uAvn!a%%/'+RmSRh694Ro`g-vaRmRhHv-]mlxCcS#`&ba~.5cD#Ta)P~=d,#Y(56H{>978H{Dd_#{2^Y%_+qbbb{6g3sERhsbU{?dfa.,`a(Xa<!aiX#(55RiG54RiHcI#T'WiU3RiVNvdwtfcRlKNvdd,#Y&RlHRlExQgf.1*^T'X#Sgf}6Wn4=]hfPrk>Rn7Jw0!&>Rn5>Rn9Lunw?&a2!,5<oq@@wqfdRlJj5Q~=d,#Y(~ARfcOuN]fdDKw;ay(}i!547E}j?cI#T(@5bV}iCbV}hdv(^^Tb?a40,b##Tbo!a*bR!a<b|a/!aKai!aU[yK=]o^g:v>ReGJwPZtK<7Rh+h<~El,Pv#5ReR@awwxjCg,ulRjDJv6&!]j!z?aQeeg>w=Sh<eeJw;!&axEzOg,Qosc!#*:wkeJ]eJ>x'h-u(!%Ro.w~h.zPdNZ(X,Ya![x{;9ReY;wkgxRiF:x?ap#Y&RmUg<s2Rkod]+UY0TZ'!a&A9sw<=bczLNvuw{gqzNhJwSaxRmCKuLay!#&s_Rf-55b^{uJvZa!!c%#(55Ri654wmiu5RiuawLu,vp!+}^%b_}Y9;wkgxba}o>A9:=b^}zKuh=a''!3awRk3c*'!#aHRk6c+Z&Rk5Rk4Jv)&!awRjSawd9*`#0?C2@EzMj8u<uJ5RmbjQrquJu3x,k>uq@_+=ayb^|W~ARkEOuN]k@7dhzV^X/X&a-#zRzSb`zXcJzTT#2WkVKvDBzW!%FzY9;5bbzWjQrquJu3Jw3%!b`zU=ayb^zQd:#X(T-a!6Vyywxh}=b]{Jg=u1RiAdGp~qHtzv!w(wA+a+a;<!aJaYai'anasb(=azRmV:Cbb{MLq2vb!%')RjuRjrRjtRjqx3jnqCw3!%')Rk(Rk+Rk&Rk)Lq2vb!%')Rj{RjxRjzRjwLq2vb!%')RjsRjpRjfRjex3jcqCw3!%')Rk'Rk*RjkRjl9<CbbzfOu4ARhxLq2vb!%')RjyRjvRjhRjgx=joq*uKvb!%')+-Rk.Rk%Rj~Rk-Rk#Rj}x=jdq*uKvb!%')+-Rk,Rk!Rj|RjmRjjRjidAq&qKs@uAv8Aa.'*-a@a&0!aM@a5[y73Dsy3Ds|3Dt):wxgI2sHJwJZt.~Gqxwsf0ikrzt}Rl0Jvy_[xj~HqzKv_A|D!&WfP8axRoVcf,U#k(v]v+ueunaXRf1Ju}'!g8u#Ri=jQw!sCunLprq>!,')~<5qeGzq9F{W=c##%s5au:5aU3CBE|;d4#X(D!a&6Vygx(b;#(=]ed?C2F{N<capoq2r[a&!aPa9,'Pw;5s:@@=I|,55w_h|@@=IzcP~=x'fCqB_2Wl2>aU@@=I|1OuNBc1Z+jTqIsBv=Wlc~Cw`fl2WlZ~AcTa%!Z+jTqIsBv=Wlb~Cw`fh2WlYk+uNqJsBv=WlSg,u3dca3#UXaMYa)TaB-=cM|7T#<bI}l5@B932:aV2G{BOuNBJq:|M!5Ezt=<B=C@a^<B57@2F{v>cB{/T#=ay<bI{3Jv6!a.6BKq0ah&+!5E}HP~Ef{978BaU@@=Iza<7d#.Y#978BaU@@=IzH~AJq0!(@@=IzG978BaU@@=IzFe,aU*Y&^^^bvJb,b:bFad!a,c2Ta>aL.bo6!a#CbTa'T#Re{2Wlh2@G{yg6t~Ro_NvdRfticuRQRllJv3&!x&c|zs@Jw3!%RflwpfkRlpKuL;%(!Re<@G|C2GzdhIvuBwgjAg-u0RjAKQB%!(GzZ@G|5NuuRl7d='T+Y#Vy[g<v~Rm!==G|>JvA!)@wma=]m1ifuaw&RmnLs@vT'!|/+[y,g:v>ReTJw1!#qX=x!eC{bLu+wT&)ZtZauq_~Graci&U#F|89:r_Lupvq!.)&2RlG8RfaC=x!eF{_h?rpWlmd&'!#X|&]k::xJey#`'T|+<E|&2@H|%dE#(^,g;u.RiEg6vjRiC9xCkA{O|zY#g=ucRmXKs0@!&*@G|m@awRknJuh!,3d(}gY}eJvj!%Rm):Jw3!%Rm+Rm-Ls0w(&!a(a#@b[|6cZ#X'7RkxWgAOu4ARn'dH'U#Y*Vz-Wm'CARm}d]*#a%^a*T'aK!a<9bV{PC=p*Jw4!&SgxcbB5r]idw(wBRmF7xFkt#&`(Rm/Rm8E|!JuY_9:Rl5=wrgr2:bbxd@xXfB(a*#T+!.X0X1Ta/a'T&RlDRfL>RlyARl9b[z[>RfZ:RlL:RfRwlg/ARl;9;RlxKv,A/!%7s69<74=BA5ba{-8Bde#`a<XaKYa1,a'P~=wxfB2bZ}}?C972@@=I}r8@55B9;5bb}G978B2@@=aybb}3j3vLv;<Jw3&!>Rfk=ayb^}4~Ad1#`*@@=aybb{w2@>==<bbz]dx+UY#^UaF!a9!bB'Ya1.!ajXa#%olRhD[y=3Dt#Ov5BrHKuMB%!(Rf^Wep~HrJwkiQjKr|~FRg)Ku+D#'!t5~GrF~?rDdV)UY,Z/_7RkuG{<~BrBg,rlsO:235B@bX}|d?a1!#`(6Vyn5@d##Y+jTv|vV~EfIj]uNpn~FRfH7Lq2vb1!a9-978BaU@@=Iz9978BbU}#~AJq0!(@@=Iz8978BaU@@=Iz7~AJQ|}!978BbU}!JvkaK!AdUa21-U#`a+(g/vsRn~Ou!5RPj:rmu9WhOjXuvvNr}:RhAj^v(pyw8unRn[kPr}p|u7vwv]RiSBd;pppzq@qHQa?(b.!a.a`@.|xa(hFv;Wiyj5uuv-7Riw~Cw`fg2WlU978BbU|wOuNBJqG!(P~EfD~CRlQcZ#X,k)u3vWs@u2]ksg;wEx'f@q1_2Wg.j]uNpn~FRfqJv]!15x'h{qG!(@@=IzK~CRl^j6v(us5x4i,#T(2WmY?C2F{1>Kq<aj1!*jTqIsBv=Wld~Cw`fj2Wl[j`v0u*~>RlT=c>Z,k#u3vWs@u2]kq<c1Z+jTqIsBv=Wle~Cw`fn2Wl]dn1#c(a(b^a2!b/bAT(bj!aDa7bu,a_a{c0!2T0g:v>ReD2@G{42@G{5~DpM~<5rc=Bx6i>{RT#RnI@zCx]y]z:2Jv[!zr5Awyk]9]k]dD(Y+X#6Vz.g=wKtgwhaCwgmTWj2Lu,w%_+/[y-B;b^xeg3u3Rj-2@bX{*KrJ<!+'@Wg(g?QRlC@Jv`!%b[zIwsfII}8JQ_@w|kW|=Jv(%!AqcOuNBJvEzh!bYzjLs@wP#(0!oy@>RkdJwMZtc3Dtd@BcG#T'9bWxg2@2Fznd*#Y+;2x'c}w<zizixNgwa#Z'U+!/!a'!a+w~g~z6wcn{Rn}wcnzRn|5Rh%=]nJg5vuRmvNvdRlvcprJu}w*az*a#!%.a.'Bot9qT]kj@Wg'ay2Gzv@Jv`!%b[zEwsfHI}1;ck#Ux`<Cbbx_Lu+w!a&0*!wko*wwo,So,}6Juqxf!E}PigQuyRm`d3(`#8>Rn%:A5B;bZ~%KvhCa!a2!x>k7#Uxb@b{#xaRk7Jw0!)>wwhlShl}6>wwhmShm}6CJvB!.x'hhvj{!!5Bwkhhbaz}x'hivjz~!5Bwkhibaz|xEhTrNu,v-vpD!a%&/)a3a.,%Ro2t[CE{)@3re9b]{%wjo09:rgc:Z&Ro6=<riifuaw&RmoKrNA!%(Ro4>Ro89;Ri`dSaL'UYzxZb)7Rka3xRhT&!,!#^1U}vbaz{>>@=be}yC@:D5bazzKu+A&!}{?ba}y>>@=be}wxBh[t`u~vJvr!%a!a()a,a0a4RoC=]o;Ju(!%RoGRhdwjh`=]oAg>w#Ro?g5vuRo=NvdRl|Ku]C.!&;RoEJvB!%RoORoMBx'h[v+_?w~h`}~5?w~hd~!xKh]oiptu-utv.vp!#%&a30a@a'a+(a/aOp(o~p!RoDJu(!%RoHRhewjha=]oBNvdRl}g>w#Ro@g5vuRo>c[#X']o<CauRoRAd-#Y':RkpauRoQKu]C.!&;RoFJvB!%RoNRoPBx'h]v+_?w~ha}t5?w~he}ue!/UbhYacXaW^Tc&a;b:a-c/#b&aja1(!cL+!bKbt!bmcRc9aIc?8[yW3Dtt94Rg`Jv}!&SiRMzBhEebShEMNuPRe>x7gL#TzuwjirRipc<Z&>on;>z=h-MSh.Mwqczx'a7vj&!>Re4@=ResJt__NuPRi*NuPRi)j]uNr|~FRfzKrJ>_+@Wfy@Wf]2WocKrJ<!+'@Wg%g/QRl@@Jv`!&awRl<wsfFIzgLu(w*!.*&ShBMwvhIRhI9;RhNx1hK'!#Sn]Mx1hK~0!#:2<H~7cNu+w7D*'1ZtW>Rn1~?rOc:Z&Rn2=<rQ<7wjh&=BSnLMc]#X(6Vz)w[b=a!U#9wzgMc3#&(RgMRitRis<x,gKt`ax!&+SioM=BSilMc3#&(RgKRinRimKurB,!&SiQMzBhDebShDM6BJQ!(P~Efx978B2@@=I}WLrJw!!,a*&@G}O@9wkibRid@@x'fKwC!&SlDMSfLMjUv~Q~EfKKv3@a+!(hFv-]mpx/hYZ(C5RiWz<o/MwkhY?So/M@x,gbvfB*&!SgEM:SoeeehFu3:Rgbda(,^TZa)X/7Sg[eb:2RgI~BrMC@wgkc:wwkcRerx3h(uUvK!&*,SnOM4Sh*MArRg;wHRh(x=h;rJvPwI!a4',a'0@Wg&=BSh/Mg>w=Rh=g3w*wwgGRgGcW(X#;Sg}M2Gzk@Jv`!&awRl=wsfGIz`dKZ*T'Y-:RhR7RhQg5u-p`j6v(us5d,#Y+~Awkia?RicOuNBwkibba}Ld6p~tyu_vbAa'a+!a/'a3aEa8a!>Sh,ebJv{!&Sh@ebSaReb9;SgwebNuPRi(NvdRl)NuPRi'hHu^<Rm^Jvv_@Wl(g;u1Si/ebKu'B&!*Sh?eb@Wl'z@aPeb95Si.ebcpputyvjB)!,&a+0a%ShAMWeK@G}C@WfJ9;RhMwvhH9w{ia}ix,hJvRA1(!zAn[MRhHx1hJ~*!#hFv(BSn[MBJQ!(@@=I~'978B2@@=I}2db.Ua<'X}+T#a0XaG2G}E;wkg|wuh!Rh!x,hZu,@)!&So0MVy)C5RiXACJvB!&5RiY5RiZg8w)cG}*T#2@bU}=KsA>(!a.3wkhZba~(x,h^u(A!&(SoCMRhb5Bz=h[eb?w~hb~6x,h_u(A!&(SoDMRhc5Bz=h]eb?w~hc~6e)aA1T#T,^^^c-bMb&blcPaP(a/!0!bA=b5c@a(!bfbrc#2afwmhARnjwchORnp2Wlf3DtsNvdRl-2@wpa<]m0bx(#:awRk2@Jw3!%RfhwpfgRlnKQB%!(G{V@G|'NuuRl6d='T+Y#VyUg<v~Rl~==G|<Jv+'!aYShC}6@B<5?ba~8@Jw3'!g2QRljhLrpWlOd+#Y'g.w'rIg>w*wgj@g-u0Rj@Lu+wT&)ZtUauq]~GrGci&U#F|39:rELrNvj!.%*RhCwunfw~nf~:9;Ri]>wtnhg;wHRnhx3hDs@v~!/+'@Wfr@9RkSNu&Rlo=@<5GzoKs0@_+@Wl+@awRkmJuh!-3d(}pY#qWJvj!%Rm(:Jw3!%Rm,Rm*de&!1U-U#`)Re;@G|.@9Ri82@wjfvRlq=@<5GzpLvOvr!).&2RlF8Rf`C=x!eE{.Jw3_g2QRlkhLrpWlPde(!#U{s,UXa*Ta'[y'g:v>ReS;x0PZ&RnlRnn~HrKJw1}f!=x!eB|2w]aP(#Xa&a*Ta.Ua2a7=]iOd'#Y&Ro&WnWg;u.RiDg6vjRiBNvdRlzhNvj]nYJuW_2Wm3x)kFze{9d])!a.!,Y01!#&aC!a3RndC=ox~BrC@2b^{pg,rlse7x'ksuq!%Rm.E{xidw(wBRmGx9o+)X#wwo-So-}69:Rl4@xSf@a#XZ'X)X,Ta(/ARl8b[xc>RfY:RlI:RfQwlg.ARl:9;Rlwdn'#^XafaQa1X1TaHTa)@b[{zcZ#X'7RkwWg@Ou4ARn&x)kG#{,g7u/RkGdH'U#Y*Vz'Wm&CARm|bx#(A]gUbUzJj9Q~=d,#Y(56H}l978H{U7d,0#U*2>ABb_xZ978BbU{e~AJQ{g!978BbU{hxMh?ad{oUYZ.x1h?{l!#:2<H{mx3n[t{vl!,&a%3Ro(z=iS}6ARnr=Bwsn^wvn`Rnbd`*T}B0!#^X'BG{c9b]{a>>@=be}F?JvS!&BG{d7BG}(Bde#`a1X,Ya@!a'P~=wxf@2bZ}I56B2@@=aybb}08@55B9;5bb}<j3vLv;<Jw3&!>Rfg=ayb^}&OuNBKuLA!)a!P~=x#fD{f2@>==<bbzl?C972@@=Ix^d6rSu,v7w*C(0a)a6#B+a%!sQ[y?3Dt%3[xn~<5rLOu!5p@Ku+D#'!t7~GrP~?rNKvlaya7'!h+v-5qMg=t|cd,U#5AAaa5Abb{S@52B5@a[@52B5Gx[iXueu;d<#`a(!/549C;ag>23ExY5@Dah89b^~689Jv)!~2b[~1Lv'w(%*!a#bX|aPrmawRe]keu7uhv-q6rxu,q`xTo]/a5aU!bNaDXbi!b-!ao!b<bwA!#5@B932:aV2G|:d-)Y#hJrL>RhG<7@C5<H|_=Cau:5aj5@B932:bJ|ng>vIbs)#?C2F|9jPv0w.vISh-MKvUaz(.!9ABbb|[5;5<H|Eg>unwfh;9:4E|YjQsBt|vjx'hYq3!(?C2F|J:2<BaY?C2F|GOu!5x,g|p{ah!-(?C2F|c9:4E|OjXuvvNr}:Rh&i[w*t|cd+U#jJvsu)vsSn~Mkfrmu9p}u7vwv]So!McW#Xa!ax5@A5aY:5;5<H|>kJv~vYrquJu3x4ib#T)2@SmZM?C2F|Bj:rmu9@xPhI(a*a#U#`a3-5Abb|L~@:RhK9:4E|0@52B5G|#C::aY?C2F|-:2<BaY?C2F|.5Jvk!a)javYrquJu3x4ia#T)2@SmYM?C2F|HAxPhH(!a#U#`a*-5Abb|4~@:RhJ9:4E|R@52B5G|F:2<BaY?C2F|Sc^#Xa2j=Qq5CJvB!-g<v{z;hhM?C2F|Zi[vrv{z;hiM?C2F|XKsA>!a)-g<v{z;h[eb?C2F|]i[vrv{z;h]eb?C2F|^iZu.vix,hZq3ah!.(?C2F|QOu!5ShXM:2<BaY?C2F|P", 13494, 2713, 49, 25, 61);

// ../../node_modules/.pnpm/entities@8.1.0/node_modules/entities/dist/internal/bin-trie-flags.js
/**
	* Bit flags & masks for the binary trie encoding used for entity decoding.
	*
	* The trie is a flat `Uint16Array`. Every node starts with one header word:
	*
	*   15..14 VALUE_LENGTH   Number of words the value occupies, +1.
	*                         0 = no value; 1 = value inline in bits 12..0;
	*                         2/3 = value in the 1/2 words after the header.
	*   13     FLAG13         If VALUE_LENGTH > 0: semicolon required ("strict"
	*                         entity; `;` is never stored as a branch).
	*                         If VALUE_LENGTH == 0: this node is a compact run.
	*   12..7  BRANCH_LENGTH  Number of branches (or run length for runs).
	*   6..0   JUMP_TABLE     Jump-table offset / single-branch char / first
	*                         run char (see below).
	*
	* Branch data follows the header and any value words. Its shape is selected
	* by (JUMP_TABLE, BRANCH_LENGTH) in the header:
	*
	*   Single branch  JUMP_TABLE = the only child's char, BRANCH_LENGTH = 0.
	*                  No branch words; the child node follows immediately.
	*   Jump table     JUMP_TABLE = first covered char (> 0), BRANCH_LENGTH =
	*                  table length. One word per covered char: 0 = no branch,
	*                  otherwise the child's offset from the END of the table,
	*                  +1 (so 0 stays the no-branch sentinel).
	*   Dictionary     JUMP_TABLE = 0, BRANCH_LENGTH = number of branches.
	*                  ceil(n/2) words of sorted keys packed two per word
	*                  (low byte first), then n pointer words storing the
	*                  child's offset from the END of the branch data.
	*   Compact run    VALUE_LENGTH = 0, FLAG13 set. BRANCH_LENGTH = run
	*                  length (3..63), JUMP_TABLE = first char; remaining run
	*                  chars packed two per word after the header. The target
	*                  node follows the packed words immediately.
	*
	* Pointers are end-relative (rather than relative to the pointer's own
	* position) because that makes the common "child encoded right after the
	* branch data" case a small constant, which compresses far better. Offsets
	* to already-encoded (shared) nodes wrap via uint16 modulo arithmetic; the
	* decoder masks navigation results with `& 0xff_ff` to match.
	*/
	var BinTrieFlags;
	(function(BinTrieFlags) {
		BinTrieFlags[BinTrieFlags["VALUE_LENGTH"] = 49152] = "VALUE_LENGTH";
		BinTrieFlags[BinTrieFlags["FLAG13"] = 8192] = "FLAG13";
		BinTrieFlags[BinTrieFlags["BRANCH_LENGTH"] = 8064] = "BRANCH_LENGTH";
		BinTrieFlags[BinTrieFlags["JUMP_TABLE"] = 127] = "JUMP_TABLE";
		/** Bits 12..0: the inline value of a VALUE_LENGTH = 1 header word. */
		BinTrieFlags[BinTrieFlags["VALUE_MASK"] = 8191] = "VALUE_MASK";
	})(BinTrieFlags || (BinTrieFlags = {}));

// ../../node_modules/.pnpm/entities@8.1.0/node_modules/entities/dist/decode.js
	var CharCodes;
	(function(CharCodes) {
		CharCodes[CharCodes["AMP"] = 38] = "AMP";
		CharCodes[CharCodes["NUM"] = 35] = "NUM";
		CharCodes[CharCodes["SEMI"] = 59] = "SEMI";
		CharCodes[CharCodes["EQUALS"] = 61] = "EQUALS";
		CharCodes[CharCodes["ZERO"] = 48] = "ZERO";
		CharCodes[CharCodes["NINE"] = 57] = "NINE";
		CharCodes[CharCodes["LOWER_A"] = 97] = "LOWER_A";
		CharCodes[CharCodes["LOWER_X"] = 120] = "LOWER_X";
	})(CharCodes || (CharCodes = {}));
	/** Bit that needs to be set to convert an upper case ASCII character to lower case */
	const TO_LOWER_BIT = 32;
	const CONSUMED_SHIFT = 21;
	const CODE_POINT_MASK = 2097151;
	/**
	* Reserved consumed field for counts of at least 2047 characters after `&`.
	* The true count is in `longNumericConsumed`.
	*/
	const CONSUMED_OVERFLOW = 2047;
	/**
	* Side channel for numeric entities of at least 2048 characters including
	* `&`. Set by `parseNumericEntity` when its consumed count reaches the
	* reserved value `CONSUMED_OVERFLOW`; callers read the true count from here.
	* A module-level slot avoids a tuple allocation on the hot path.
	*/
	let longNumericConsumed = 0;
	/**
	* Extract the consumed count from a `parseNumericEntity` packed result,
	* recovering the true length from `longNumericConsumed` when the packed
	* field contains the sentinel. Read it before the next `parseNumericEntity`
	* call, which may overwrite the side channel. This helper owns that protocol.
	* @param packed Packed result of `parseNumericEntity`.
	*/
	function unpackConsumed(packed) {
		const consumed = packed >>> CONSUMED_SHIFT;
		return consumed === CONSUMED_OVERFLOW ? longNumericConsumed : consumed;
	}
	/**
	* Unsigned subtraction trick: (code - lo) >>> 0 wraps negatives to large
	* values, so a single `<=` covers the entire [lo..hi] range check.
	* @param code Code point to check.
	*/
	function isNumber(code) {
		return code - CharCodes.ZERO >>> 0 <= 9;
	}
	function isHexadecimalCharacter(code) {
		return (code | TO_LOWER_BIT) - CharCodes.LOWER_A >>> 0 <= 5;
	}
	function isAlpha(code) {
		return (code | TO_LOWER_BIT) - CharCodes.LOWER_A >>> 0 <= 25;
	}
	/**
	* Checks if the given character is a valid end character for an entity in an attribute.
	*
	* Attribute values that aren't terminated properly aren't parsed, and shouldn't lead to a parser error.
	* See the example in https://html.spec.whatwg.org/multipage/parsing.html#named-character-reference-state
	* @param code Code point to check.
	*/
	function isEntityInAttributeInvalidEnd(code) {
		return code === CharCodes.EQUALS || isAlpha(code) || isNumber(code);
	}
	var EntityDecoderState;
	(function(EntityDecoderState) {
		EntityDecoderState[EntityDecoderState["EntityStart"] = 0] = "EntityStart";
		EntityDecoderState[EntityDecoderState["NumericStart"] = 1] = "NumericStart";
		EntityDecoderState[EntityDecoderState["NumericDecimal"] = 2] = "NumericDecimal";
		EntityDecoderState[EntityDecoderState["NumericHex"] = 3] = "NumericHex";
		EntityDecoderState[EntityDecoderState["NamedEntity"] = 4] = "NamedEntity";
	})(EntityDecoderState || (EntityDecoderState = {}));
	/**
	* Decoding mode for named entities.
	*/
	var DecodingMode;
	(function(DecodingMode) {
		/** Entities in text nodes that can end with any character. */
		DecodingMode[DecodingMode["Legacy"] = 0] = "Legacy";
		/** Only allow entities terminated with a semicolon. */
		DecodingMode[DecodingMode["Strict"] = 1] = "Strict";
		/** Entities in attributes have limitations on ending characters. */
		DecodingMode[DecodingMode["Attribute"] = 2] = "Attribute";
	})(DecodingMode || (DecodingMode = {}));
	/**
	* Determines the branch of the current node that is taken given the current
	* character. This function is used to traverse the trie.
	*
	* See `BinTrieFlags` for the branch-data layouts handled here.
	* @param decodeTree The trie.
	* @param current The current node's header word.
	* @param nodeIndex Index of the node's first branch-data word (the header
	*   plus any value words have been skipped by the caller).
	* @param char The current character.
	* @returns The index of the next node, or -1 if no branch is taken.
	*/
	function determineBranch(decodeTree, current, nodeIndex, char) {
		const branchCount = (current & BinTrieFlags.BRANCH_LENGTH) >> 7;
		const jumpOffset = current & BinTrieFlags.JUMP_TABLE;
		if (jumpOffset) {
			if (branchCount === 0) return char === jumpOffset ? nodeIndex : -1;
			const slot = char - jumpOffset;
			if (slot >>> 0 >= branchCount) return -1;
			const stored = decodeTree[nodeIndex + slot];
			return stored === 0 ? -1 : nodeIndex + branchCount + stored - 1 & 65535;
		}
		if (branchCount === 0) return -1;
		const packedKeySlots = branchCount + 1 >> 1;
		const branchEnd = nodeIndex + packedKeySlots + branchCount;
		for (let index = 0; index < branchCount; index++) {
			const key = decodeTree[nodeIndex + (index >> 1)] >> ((index & 1) << 3) & 255;
			if (key === char) return branchEnd + decodeTree[nodeIndex + packedKeySlots + index] & 65535;
			if (key > char) return -1;
		}
		return -1;
	}
	/**
	* Read the decoded value from a trie node.
	* @param decodeTree The trie.
	* @param nodeIndex The index of the node.
	* @param valueLength The length of the value (1, 2, or 3).
	* @returns The decoded string.
	*/
	function readTrieValue(decodeTree, nodeIndex, valueLength) {
		if (valueLength === 1) return String.fromCharCode(decodeTree[nodeIndex] & BinTrieFlags.VALUE_MASK);
		if (valueLength === 2) return String.fromCharCode(decodeTree[nodeIndex + 1]);
		return String.fromCharCode(decodeTree[nodeIndex + 1], decodeTree[nodeIndex + 2]);
	}
	/**
	* Parse a numeric entity (`&#DDD;` or `&#xHHH;`).
	*
	* Encodes the result as `(consumed << CONSUMED_SHIFT) | codepoint` (see
	* the packing comment at the top of the file; overlong entities spill
	* their length into `longNumericConsumed`). Returns 0 when no digits were
	* found.
	*
	* This is the sync counterpart of the streaming
	* `EntityDecoder#stateNumericDecimal` / `#stateNumericHex`. Digit parsing
	* matches those methods; only this packed result needs a value clamp.
	* @param input       The input string.
	* @param numberStart Index of the `#` character.
	* @param inputLength Cached `input.length`.
	*/
	function parseNumericEntity(input, numberStart, inputLength) {
		let offset = numberStart + 1;
		let cp = 0;
		let digitStart = offset;
		if (offset < inputLength && (input.charCodeAt(offset) | TO_LOWER_BIT) === CharCodes.LOWER_X) {
			offset += 1;
			digitStart = offset;
			while (offset < inputLength) {
				const char = input.charCodeAt(offset);
				if (isNumber(char)) cp = cp * 16 + (char - CharCodes.ZERO);
				else if (isHexadecimalCharacter(char)) cp = cp * 16 + ((char | TO_LOWER_BIT) - CharCodes.LOWER_A + 10);
				else break;
				offset += 1;
			}
		} else while (offset < inputLength) {
			const digit = input.charCodeAt(offset) - CharCodes.ZERO;
			if (digit >>> 0 > 9) break;
			cp = cp * 10 + digit;
			offset += 1;
		}
		if (offset === digitStart) return 0;
		if (offset < inputLength && input.charCodeAt(offset) === CharCodes.SEMI) offset += 1;
		if (cp > 1114111) cp = 1114112;
		let consumed = offset - numberStart;
		if (consumed >= CONSUMED_OVERFLOW) {
			longNumericConsumed = consumed;
			consumed = CONSUMED_OVERFLOW;
		}
		return consumed << CONSUMED_SHIFT | cp;
	}
	/**
	* Decode all entities in `input` using the HTML trie.
	*
	* Hard-wired to `htmlDecodeTree`: the inline root navigation below assumes
	* the HTML root's jump-table shape, so this must not be generalized to
	* other tries (the XML trie's dictionary root would silently match no
	* entities — `decodeXML` has its own hand-coded fast path instead).
	* @param input      The string to decode.
	* @param isStrict Only match semicolon-terminated entities.
	* @param isAttribute Whether to apply attribute-specific parsing rules (disallowing certain non-semicolon terminators).
	* @returns The decoded string.
	*/
	function decodeWithTrie(input, isStrict, isAttribute) {
		const decodeTree = htmlDecodeTree;
		let offset = input.indexOf("&");
		if (offset < 0) return input;
		const inputLength = input.length;
		let chunkStart = 0;
		let result = "";
		const root = decodeTree[0];
		const rootJumpOffset = root & BinTrieFlags.JUMP_TABLE;
		const rootBranchCount = (root & BinTrieFlags.BRANCH_LENGTH) >> 7;
		do {
			const entityStart = offset + 1;
			const firstChar = input.charCodeAt(entityStart);
			let consumed;
			let value;
			if (firstChar === CharCodes.NUM) {
				const packed = parseNumericEntity(input, entityStart, inputLength);
				consumed = unpackConsumed(packed);
				if (isStrict && consumed > 0 && input.charCodeAt(entityStart + consumed - 1) !== CharCodes.SEMI) consumed = 0;
				value = consumed === 0 ? "" : codePointToString(packed & CODE_POINT_MASK);
			} else if (isAlpha(firstChar)) {
				consumed = 0;
				value = "";
				const rootSlotIndex = firstChar - rootJumpOffset;
				let nodeIndex;
				if (rootSlotIndex >>> 0 < rootBranchCount) {
					const stored = decodeTree[1 + rootSlotIndex];
					nodeIndex = stored === 0 ? -1 : rootBranchCount + stored & 65535;
				} else nodeIndex = -1;
				let bestNodeIndex = 0;
				let bestValueLength = 0;
				let current = nodeIndex < 0 ? 0 : decodeTree[nodeIndex];
				let index = entityStart + 1;
				trie: while (index < inputLength) {
					while ((current & (BinTrieFlags.VALUE_LENGTH | BinTrieFlags.FLAG13)) === 0 && (current & BinTrieFlags.JUMP_TABLE) !== 0) {
						const jumpOffset = current & BinTrieFlags.JUMP_TABLE;
						const branchCount = (current & BinTrieFlags.BRANCH_LENGTH) >> 7;
						if (branchCount === 0) {
							if (input.charCodeAt(index) !== jumpOffset) break trie;
							nodeIndex += 1;
						} else {
							const slot = input.charCodeAt(index) - jumpOffset;
							if (slot >>> 0 >= branchCount) break trie;
							const stored = decodeTree[nodeIndex + 1 + slot];
							if (stored === 0) break trie;
							nodeIndex = nodeIndex + branchCount + stored & 65535;
						}
						current = decodeTree[nodeIndex];
						index += 1;
						if (index >= inputLength) break trie;
					}
					if ((current & (BinTrieFlags.VALUE_LENGTH | BinTrieFlags.FLAG13)) === BinTrieFlags.FLAG13) {
						const runLength = (current & BinTrieFlags.BRANCH_LENGTH) >> 7;
						if (input.charCodeAt(index) !== (current & BinTrieFlags.JUMP_TABLE)) break;
						index += 1;
						const remaining = runLength - 1;
						let wordIndex = nodeIndex + 1;
						let charIndexInPacked = 0;
						for (; charIndexInPacked + 1 < remaining; charIndexInPacked += 2) {
							const packed = decodeTree[wordIndex];
							if (input.charCodeAt(index) !== (packed & 255)) break trie;
							index += 1;
							if (input.charCodeAt(index) !== (packed >> 8 & 255)) break trie;
							index += 1;
							wordIndex += 1;
						}
						if (charIndexInPacked < remaining) {
							if (input.charCodeAt(index) !== (decodeTree[wordIndex] & 255)) break;
							index += 1;
						}
						nodeIndex += 1 + (runLength >> 1);
						current = decodeTree[nodeIndex];
						continue;
					}
					const valueLength = current >>> 14;
					const char = input.charCodeAt(index);
					if (valueLength !== 0) {
						if (char === CharCodes.SEMI) {
							consumed = index - entityStart + 1;
							value = valueLength === 1 ? String.fromCharCode(current & BinTrieFlags.VALUE_MASK) : readTrieValue(decodeTree, nodeIndex, valueLength);
							break;
						}
						if (!isStrict && (current & BinTrieFlags.FLAG13) === 0) {
							consumed = index - entityStart;
							bestNodeIndex = nodeIndex;
							bestValueLength = valueLength;
						}
						if (valueLength === 1) break;
					}
					const next = determineBranch(decodeTree, current, nodeIndex + (valueLength || 1), char);
					if (next < 0) break;
					nodeIndex = next;
					current = decodeTree[nodeIndex];
					index += 1;
				}
				if (value === "") {
					const finalVL = current >>> 14;
					if (finalVL !== 0 && !isStrict && (current & BinTrieFlags.FLAG13) === 0) {
						consumed = index - entityStart;
						bestNodeIndex = nodeIndex;
						bestValueLength = finalVL;
					}
					if (consumed > 0) value = readTrieValue(decodeTree, bestNodeIndex, bestValueLength);
				}
			} else {
				consumed = 0;
				value = "";
			}
			if (consumed === 0 || isAttribute && firstChar !== CharCodes.NUM && input.charCodeAt(entityStart + consumed - 1) !== CharCodes.SEMI && entityStart + consumed < inputLength && isEntityInAttributeInvalidEnd(input.charCodeAt(entityStart + consumed))) offset = entityStart;
			else {
				if (chunkStart < offset) result += input.slice(chunkStart, offset);
				result += value;
				offset = chunkStart = entityStart + consumed;
			}
			if (input.charCodeAt(offset) !== CharCodes.AMP) offset = input.indexOf("&", offset);
		} while (offset >= 0);
		return result + input.slice(chunkStart);
	}
	/**
	* Decodes an HTML string, requiring all entities to be terminated by a semicolon.
	* @param htmlString The string to decode.
	* @returns The decoded string.
	*/
	function decodeHTMLStrict(htmlString) {
		return decodeWithTrie(htmlString, true, false);
	}

// ../../node_modules/.pnpm/linkify-it@6.1.0/node_modules/linkify-it/build/index.mjs
	var REBuilder = class {
		src_Any = Any.source;
		src_Cc = Cc.source;
		src_Z = Z.source;
		src_P = P.source;
		src_ZPCc = [
			this.src_Z,
			this.src_P,
			this.src_Cc
		].join("|");
		src_ZCc = [this.src_Z, this.src_Cc].join("|");
		cache = {};
		opts = {
			maxLength: 1e4,
			urlAuth: false,
			schema_names: []
		};
		constructor(opts = {}) {
			this.opts = {
				...this.opts,
				...opts
			};
		}
		set(opts = {}) {
			this.opts = {
				...this.opts,
				...opts
			};
			this.cache = {};
			return this;
		}
		escapeRE(str) {
			return str.replace(/[.?*+^$[\]\\(){}|-]/g, "\\$&");
		}
		nestedPairRE(open, close, depth = 4) {
			const openRE = this.escapeRE(open);
			const closeRE = this.escapeRE(close);
			const atom = `(?:(?!${this.src_ZCc}|${openRE}|${closeRE}).)`;
			let pair = `${openRE}${atom}{0,1000}${closeRE}`;
			for (let level = 2; level <= depth; level++) pair = `${openRE}(?:${atom}|${pair}){0,1000}${closeRE}`;
			return pair;
		}
		get_text_separators() {
			return this.cache.text_separators ??= /[><\uff5c]/;
		}
		get_pseudo_letter() {
			return this.cache.src_pseudo_letter ??= new RegExp(`(?:(?!${this.get_text_separators().source}|${this.src_ZPCc})${this.src_Any})`);
		}
		get_ipv4_addr() {
			return this.cache.src_ip4 ??= /* @__PURE__ */ new RegExp("(?:(?:25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9][0-9]|[0-9])[.]){3}(?:25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9][0-9]|[0-9])");
		}
		get_ipv6_addr() {
			const h16 = "[0-9A-Fa-f]{1,4}";
			const ls32 = `(?:(?:${h16}:${h16})|${this.get_ipv4_addr().source})`;
			return this.cache.src_ip6_addr ??= new RegExp(`(?:(?:${h16}:){6}${ls32}|::(?:${h16}:){5}${ls32}|(?:${h16})?::(?:${h16}:){4}${ls32}|(?:(?:${h16}:){0,1}${h16})?::(?:${h16}:){3}${ls32}|(?:(?:${h16}:){0,2}${h16})?::(?:${h16}:){2}${ls32}|(?:(?:${h16}:){0,3}${h16})?::${h16}:${ls32}|(?:(?:${h16}:){0,4}${h16})?::${ls32}|(?:(?:${h16}:){0,5}${h16})?::${h16}|(?:(?:${h16}:){0,6}${h16})?::)`);
		}
		get_ipv6_url_host() {
			return this.cache.src_ip6_host ??= new RegExp(`\\[${this.get_ipv6_addr().source}\\]`);
		}
		get_ipv6_mail_host() {
			return this.cache.src_ipv6_mail_host ??= new RegExp(`\\[IPv6:${this.get_ipv6_addr().source}\\]`);
		}
		get_auth() {
			return this.cache.src_auth ??= new RegExp(`(?:(?:(?!${this.src_ZCc}|[@/\\[\\]()]).){1,50}@)?`);
		}
		get_port() {
			return this.cache.src_port ??= /* @__PURE__ */ new RegExp("(?::(?:6(?:[0-4]\\d{3}|5(?:[0-4]\\d{2}|5(?:[0-2]\\d|3[0-5])))|[1-5]?\\d{1,4}))?");
		}
		get_host_terminator() {
			return this.cache.src_host_terminator ??= new RegExp(`(?=$|${this.get_text_separators().source}|${this.src_ZPCc})(?!${this.opts["---"] ? "-(?!--)|" : "-|"}_|:\\d|\\.-|\\.(?!$|${this.src_ZPCc}))`);
		}
		get_path_terminator() {
			return this.cache.src_path_terminator ??= new RegExp(`${this.src_ZPCc}|${this.get_text_separators().source}`);
		}
		get_path() {
			return this.cache.src_path ??= new RegExp(`(?:[/?#](?:${this.nestedPairRE("[", "]")}|${this.nestedPairRE("(", ")")}|${this.nestedPairRE("{", "}")}|\\"(?:(?!${this.src_ZCc}|["]).){1,100}\\"|\\'(?:(?!${this.src_ZCc}|[']).){1,100}\\'|\\'(?=${this.get_pseudo_letter().source}|[-])|\\.{2,20}[:]?[a-zA-Z0-9%/&]|\\.(?!${this.src_ZCc}|[.]|$)|` + (this.opts["---"] ? "\\-(?!--(?:[^-]|$))(?:-{0,19})|" : "\\-{1,20}|") + `,(?!${this.src_ZCc}|$)|;(?!${this.src_ZCc}|$)|\\!{1,20}(?!${this.src_ZCc}|[!]|$)|\\?(?!${this.src_ZCc}|[?]|$)|` + this.get_path_extra().source + `[\\\\/:%@#&=_~*]|(?!${this.get_path_terminator().source}).){1,${this.opts.maxLength}}|\\/)?`);
		}
		get_mail_name() {
			return this.cache.src_mail_name ??= /* @__PURE__ */ new RegExp("[-!#$%&'*+/=?^_`{|}~a-zA-Z0-9](?:[-!#$%&'*+/=?^_`{|}~a-zA-Z0-9]|[.](?=[-!#$%&'*+/=?^_`{|}~a-zA-Z0-9])){0,63}");
		}
		get_xn() {
			return this.cache.src_xn ??= /* @__PURE__ */ new RegExp("xn--[a-z0-9\\-]{1,59}");
		}
		get_tld() {
			if (this.cache.tld) return this.cache.tld;
			const tlds_src = [...new Set(this.opts.tlds || [])].sort().reverse().join("|");
			this.cache.tld = new RegExp(`${tlds_src || "$#none#$"}|${this.get_xn().source}`);
			return this.cache.tld;
		}
		get_domain_root() {
			return this.cache.src_domain_root ??= new RegExp("(?:" + this.get_xn().source + `|${this.get_pseudo_letter().source}{1,63})`);
		}
		get_domain() {
			return this.cache.src_domain ??= new RegExp("(?:" + this.get_xn().source + `|(?:${this.get_pseudo_letter().source})|(?:${this.get_pseudo_letter().source}(?:-|${this.get_pseudo_letter().source}){0,61}${this.get_pseudo_letter().source}))`);
		}
		get_url_host_port() {
			return this.cache.url_host_port ??= new RegExp("(?:" + this.get_ipv6_url_host().source + `|(?:(?:(?:${this.get_domain().source})\\.){0,10}${this.get_domain().source}))` + this.get_port().source + this.get_host_terminator().source);
		}
		get_fuzzy_url_host_port() {
			return this.cache.fuzzy_url_host_port ??= new RegExp("(?:" + (this.opts.fuzzyIP ? this.get_ipv4_addr().source + "|" : "") + `(?:(?:(?:${this.get_domain().source})\\.){1,10}(?:${this.get_tld().source})))` + this.get_host_terminator().source);
		}
		get_mail_host() {
			return this.cache.src_mail_host ??= new RegExp("(?:" + this.get_ipv6_mail_host().source + `|(?:(?:(?:${this.get_domain().source})\\.){0,4}${this.get_domain().source}))` + this.get_host_terminator().source);
		}
		get_fuzzy_mail_host() {
			return this.cache.src_fuzzy_mail_host ??= new RegExp("(?:" + this.get_ipv6_mail_host().source + `|(?:(?:(?:${this.get_domain().source})[.]){1,4}${this.get_domain_root().source}))` + this.get_host_terminator().source);
		}
		get_path_extra() {
			return this.cache.src_path_extra ??= /* @__PURE__ */ new RegExp("");
		}
		get_fuzzy_mail_host_search() {
			return this.cache.mail_fuzzy_host_search ??= new RegExp(`@${this.get_fuzzy_mail_host().source}`, "ig");
		}
		get_fuzzy_link_search() {
			return this.cache.link_fuzzy_search ??= new RegExp(`(^|(?![.:/\\-_@])(?:[$+<=>^\`|\uff5c]|${this.src_ZPCc}))(?:(?![$+<=>^\`|\uff5c])${this.get_fuzzy_url_host_port().source}${this.get_path().source})`, "ig");
		}
		get_http_validator() {
			return this.cache.http_validator ??= new RegExp("\\/\\/" + (this.opts.urlAuth ? this.get_auth().source : "") + this.get_url_host_port().source + this.get_path().source, "iy");
		}
		get_relative_proto_validator() {
			return this.cache.relative_proto_validator ??= new RegExp((this.opts.urlAuth ? this.get_auth().source : "") + `(?:localhost|${this.get_ipv6_url_host().source}|(?:(?:${this.get_domain().source})[.]){1,10}${this.get_domain_root().source})` + this.get_port().source + this.get_host_terminator().source + this.get_path().source, "iy");
		}
		get_mail_name_validator() {
			return this.cache.mail_name_validator ??= new RegExp(`(?:^|${this.get_text_separators().source}|"|\\(|${this.src_ZCc})(${this.get_mail_name().source})$`);
		}
		get_mailto_validator() {
			return this.cache.mailto_validator ??= new RegExp(`${this.get_mail_name().source}@${this.get_mail_host().source}`, "iy");
		}
		get_schema_names() {
			return this.cache.schema_names ??= new RegExp((this.opts.schema_names || []).map((name) => this.escapeRE(name)).join("|"));
		}
		get_schema_search() {
			return this.cache.schema_search ??= new RegExp(`(^|(?!_)(?:[><\uff5c]|${this.src_ZPCc}))(${this.get_schema_names().source})`, "ig");
		}
		get_schema_at_start() {
			return this.cache.schema_at_start ??= new RegExp(`^${this.get_schema_search().source}`, "i");
		}
	};
	var web_schema = {
		validate: (text, pos, self) => {
			const re = self.re.get_http_validator();
			re.lastIndex = pos;
			const m = re.exec(text);
			return m ? m[0].length : 0;
		},
		normalize: (match, self) => self.normalize(match)
	};
	var defaultSchemas = {
		"http:": web_schema,
		"https:": web_schema,
		"ftp:": web_schema,
		"//": {
			validate: function(text, pos, self) {
				const re = self.re.get_relative_proto_validator();
				re.lastIndex = pos;
				const m = re.exec(text);
				if (m) {
					if (pos >= 3 && text[pos - 3] === ":") return 0;
					if (pos >= 3 && text[pos - 3] === "/") return 0;
					return m[0].length;
				}
				return 0;
			},
			normalize: (match, self) => self.normalize(match)
		},
		"mailto:": {
			validate: function(text, pos, self) {
				const re = self.re.get_mailto_validator();
				re.lastIndex = pos;
				const m = re.exec(text);
				return m ? m[0].length : 0;
			},
			normalize: (match, self) => self.normalize(match)
		}
	};
	var tlds_2ch = "a:cdefgilmnoqrstuwxz|b:abdefghijmnorstvwyz|c:acdfghiklmnoruvwxyz|d:ejkmoz|e:cegrstu|f:ijkmor|g:abdefghilmnpqrstuwy|h:kmnrtu|i:delmnoqrst|j:emop|k:eghimnprwyz|l:abcikrstuvy|m:acdeghklmnopqrstuvwxyz|n:acefgilopruz|o:m|p:aefghklmnrstwy|q:a|r:eosuw|s:abcdeghijklmnortuvxyz|t:cdfghjklmnortvwz|u:agksyz|v:aceginu|w:fs|y:et|z:amw";
	var tlds_default = "biz|com|edu|gov|net|org|pro|web|xxx|aero|asia|coop|info|museum|name|shop|рф";
	function unpackTlds() {
		const result = tlds_default.split("|");
		tlds_2ch.split("|").forEach((item) => {
			const sep = item.indexOf(":");
			const prefix = item.slice(0, sep);
			for (const suffix of item.slice(sep + 1)) result.push(prefix + suffix);
		});
		return result;
	}
	var defaultOptions = {
		fuzzyLink: false,
		fuzzyEmail: true,
		fuzzyIP: false,
		"---": false,
		tlds: unpackTlds(),
		urlAuth: false,
		maxLength: 1e4
	};
	/**
	* Match result returned by {@link LinkifyIt.match} and
	* {@link LinkifyIt.matchAtStart}.
	*
	* @category types
	*/
	var Match = class {
		/** Prefix (protocol) for matched string. Empty for fuzzy links. */
		schema;
		/** First position of matched string. */
		index;
		/** Next position after matched string. */
		lastIndex;
		/** Matched string. */
		raw;
		/** Normalized text of matched string. */
		text;
		/** Normalized URL of matched string. */
		url;
		constructor(text, schema, index, lastIndex) {
			const raw = text.slice(index, lastIndex);
			this.schema = schema.toLowerCase();
			this.index = index;
			this.lastIndex = lastIndex;
			this.raw = raw;
			this.text = raw;
			this.url = raw;
		}
	};
	/** Linkifier instance. */
	var LinkifyIt = class {
		__opts__;
		__schemas__;
		re;
		/**
		* Creates new linkifier instance.
		*
		* By default understands:
		*
		* - `http(s)://...` , `ftp://...`, `mailto:...` & `//...` links
		* - "fuzzy" emails (foo@bar.com).
		*
		* See {@link LinkifyConstructorOptions} for available options.
		*
		* @param options Recognition options.
		*
		* @example
		* ```javascript
		* import { LinkifyIt } from 'linkify-it'
		*
		* const linkify = new LinkifyIt({ fuzzyLink: true })
		*
		* linkify
		*   .tlds(require('tlds'))       // Reload with full TLD list
		*   .tlds('onion', true)         // Add unofficial `.onion` domain
		*   .add('ftp:', null)           // Disable `ftp:` protocol
		*   .set({ fuzzyIP: true })      // Enable IPs in fuzzy links
		*
		* console.log(linkify.test('Site github.com!')) // true
		* console.log(linkify.match('Site github.com!'))
		* ```
		*/
		constructor(options = {}) {
			const { rebuilder, ...linkifyOptions } = options;
			this.__opts__ = {
				...defaultOptions,
				...linkifyOptions
			};
			this.__schemas__ = { ...defaultSchemas };
			this.re = rebuilder || new REBuilder();
			this.re.set({
				...this.__opts__,
				schema_names: Object.keys(this.__schemas__)
			});
		}
		/**
		* Add new rule definition.
		*
		* `schema` is a link prefix (usually, protocol name with `:` at the end,
		* `skype:` for example). `linkify-it` makes sure that prefix is not
		* preceded with alphanumeric char and symbols. Only whitespaces and
		* punctuation allowed.
		*
		* `definition` is a rule to check tail after link prefix. To disable an
		* existing rule, pass `null`.
		*
		* @param schema Rule name (fixed pattern prefix).
		* @param definition Schema definition, or `null` to disable the rule.
		*
		* See [twitter mentions example](https://github.com/markdown-it/linkify-it/blob/master/examples/twitter.mjs).
		*/
		add(schema, definition = null) {
			if (!definition) delete this.__schemas__[schema];
			else {
				const def = {
					normalize: (match, self) => self.normalize(match),
					...definition
				};
				this.__schemas__[schema] = def;
			}
			this.re.set({
				...this.__opts__,
				schema_names: Object.keys(this.__schemas__)
			});
			return this;
		}
		/**
		* Set recognition options for links without schema.
		*
		* @param options Recognition options.
		*/
		set(options = {}) {
			this.__opts__ = {
				...this.__opts__,
				...options
			};
			this.re.set({
				...this.__opts__,
				schema_names: Object.keys(this.__schemas__)
			});
			return this;
		}
		/**
		* Searches linkifiable pattern and returns `true` on success or `false` on fail.
		*
		* @param text Text to scan.
		*/
		test(text) {
			if (!text.length) return false;
			let m, re;
			re = this.re.get_schema_search();
			re.lastIndex = 0;
			while ((m = re.exec(text)) !== null) if (this.testSchemaAt(text, m[2], re.lastIndex)) return true;
			if (this.__opts__.fuzzyLink && this.__schemas__["http:"]) {
				re = this.re.get_fuzzy_link_search();
				re.lastIndex = 0;
				if (re.exec(text) !== null) return true;
			}
			if (this.__opts__.fuzzyEmail && this.__schemas__["mailto:"]) {
				if (text.indexOf("@") >= 0) {
					const mailHostRe = this.re.get_fuzzy_mail_host_search();
					const mailNameRe = this.re.get_mail_name_validator();
					mailHostRe.lastIndex = 0;
					while ((m = mailHostRe.exec(text)) !== null) {
						const name = text.slice(Math.max(0, m.index - 65), m.index);
						if (mailNameRe.test(name)) return true;
					}
				}
			}
			return false;
		}
		/**
		* Similar to {@link LinkifyIt.test} but checks only specific protocol tail exactly
		* at given position. Returns length of found pattern (0 on fail).
		*
		* @param text Text to scan.
		* @param schema Rule (schema) name.
		* @param pos Text offset to check from.
		*/
		testSchemaAt(text, schema, pos) {
			if (!this.__schemas__[schema.toLowerCase()]) return 0;
			return this.__schemas__[schema.toLowerCase()].validate(text.slice(0, pos + this.__opts__.maxLength), pos, this);
		}
		/**
		* Returns array of found link descriptions or `null` on fail. We strongly
		* recommend to use {@link LinkifyIt.test} first, for best speed.
		*
		* @param text Text to scan.
		*/
		match(text) {
			const result = [];
			const schemaRe = this.re.get_schema_search();
			let fuzzyLinkRe;
			let mailHostRe;
			let mailNameRe;
			let fuzzyLinkCandidate;
			let fuzzyEmailCandidate;
			let schemaPrefix;
			let schemaDone = false;
			let fuzzyLinkDone = false;
			let fuzzyEmailDone = false;
			let pos = 0;
			if (!text.length) return null;
			schemaRe.lastIndex = 0;
			if (this.__opts__.fuzzyLink && this.__schemas__["http:"]) {
				fuzzyLinkRe = this.re.get_fuzzy_link_search();
				fuzzyLinkRe.lastIndex = 0;
			}
			if (this.__opts__.fuzzyEmail && this.__schemas__["mailto:"]) {
				mailHostRe = this.re.get_fuzzy_mail_host_search();
				mailHostRe.lastIndex = 0;
				mailNameRe = this.re.get_mail_name_validator();
			}
			for (;;) {
				const scanFrom = Math.max(pos - 1, 0);
				if (mailHostRe && mailNameRe && !fuzzyEmailDone && (!fuzzyEmailCandidate || fuzzyEmailCandidate.index < pos)) {
					if (mailHostRe.lastIndex < scanFrom) mailHostRe.lastIndex = scanFrom;
					for (;;) {
						const m = mailHostRe.exec(text);
						if (!m) {
							fuzzyEmailDone = true;
							fuzzyEmailCandidate = void 0;
							break;
						}
						const name = mailNameRe.exec(text.slice(Math.max(0, m.index - 65), m.index));
						if (!name) continue;
						fuzzyEmailCandidate = {
							schema: "mailto:",
							index: m.index - name[1].length,
							lastIndex: m.index + m[0].length
						};
						if (fuzzyEmailCandidate.index >= pos) break;
						if (mailHostRe.lastIndex < scanFrom) mailHostRe.lastIndex = scanFrom;
					}
				}
				if (fuzzyLinkRe && !fuzzyLinkDone && (!fuzzyLinkCandidate || fuzzyLinkCandidate.index < pos)) {
					if (fuzzyLinkRe.lastIndex < scanFrom) fuzzyLinkRe.lastIndex = scanFrom;
					for (;;) {
						const m = fuzzyLinkRe.exec(text);
						if (!m) {
							fuzzyLinkDone = true;
							fuzzyLinkCandidate = void 0;
							break;
						}
						fuzzyLinkCandidate = {
							schema: "",
							index: m.index + m[1].length,
							lastIndex: m.index + m[0].length
						};
						if (fuzzyLinkCandidate.index >= pos) break;
						if (fuzzyLinkRe.lastIndex < scanFrom) fuzzyLinkRe.lastIndex = scanFrom;
					}
				}
				let fuzzyCandidate = fuzzyEmailCandidate;
				if (!fuzzyCandidate || fuzzyLinkCandidate && (fuzzyLinkCandidate.index < fuzzyCandidate.index || fuzzyLinkCandidate.index === fuzzyCandidate.index && fuzzyLinkCandidate.lastIndex > fuzzyCandidate.lastIndex)) fuzzyCandidate = fuzzyLinkCandidate;
				let schemaCandidate;
				if (!schemaDone) for (;;) {
					if (!schemaPrefix) {
						if (schemaRe.lastIndex < scanFrom) schemaRe.lastIndex = scanFrom;
						const m = schemaRe.exec(text);
						if (!m) {
							schemaDone = true;
							break;
						}
						schemaPrefix = {
							schema: m[2],
							index: m.index + m[1].length,
							lastIndex: m.index + m[0].length
						};
					}
					if (schemaPrefix.index < pos) {
						schemaPrefix = void 0;
						continue;
					}
					if (fuzzyCandidate && schemaPrefix.index > fuzzyCandidate.index) break;
					const prefix = schemaPrefix;
					schemaPrefix = void 0;
					const len = this.testSchemaAt(text, prefix.schema, prefix.lastIndex);
					if (len) {
						schemaCandidate = {
							schema: prefix.schema,
							index: prefix.index,
							lastIndex: prefix.lastIndex + len
						};
						break;
					}
				}
				let candidate = schemaCandidate;
				if (!candidate || fuzzyEmailCandidate && (fuzzyEmailCandidate.index < candidate.index || fuzzyEmailCandidate.index === candidate.index && fuzzyEmailCandidate.lastIndex > candidate.lastIndex)) candidate = fuzzyEmailCandidate;
				if (!candidate || fuzzyLinkCandidate && (fuzzyLinkCandidate.index < candidate.index || fuzzyLinkCandidate.index === candidate.index && fuzzyLinkCandidate.lastIndex > candidate.lastIndex)) candidate = fuzzyLinkCandidate;
				if (!candidate) break;
				if (candidate === fuzzyEmailCandidate) fuzzyEmailCandidate = void 0;
				else if (candidate === fuzzyLinkCandidate) fuzzyLinkCandidate = void 0;
				const match = new Match(text, candidate.schema, candidate.index, candidate.lastIndex);
				if (match.schema) this.__schemas__[match.schema].normalize(match, this);
				else this.normalize(match);
				result.push(match);
				pos = candidate.lastIndex;
			}
			if (result.length) return result;
			return null;
		}
		/**
		* Returns fully-formed (not fuzzy) link if it starts at the beginning
		* of the string, and null otherwise.
		*
		* @param text Text to scan.
		*/
		matchAtStart(text) {
			if (!text.length) return null;
			const m = this.re.get_schema_at_start().exec(text);
			if (!m) return null;
			const len = this.testSchemaAt(text, m[2], m[0].length);
			if (!len) return null;
			const match = new Match(text, m[2], m.index + m[1].length, m.index + m[0].length + len);
			this.__schemas__[match.schema].normalize(match, this);
			return match;
		}
		/**
		* Load (or merge) new TLDs list. Those are used for fuzzy links (without
		* prefix) to avoid false positives. By default this algorithm is used:
		*
		* - hostname with any 2-letter root zones are ok.
		* - biz|com|edu|gov|net|org|pro|web|xxx|aero|asia|coop|info|museum|name|shop|рф
		*   are ok.
		* - encoded (`xn--...`) root zones are ok.
		*
		* If list is replaced, then exact match for 2-chars root zones will be checked.
		*
		* @param list List of TLDs.
		* @param keepOld Merge with current list if `true` (`false` by default).
		*/
		tlds(list, keepOld = false) {
			list = Array.isArray(list) ? list : [list];
			if (!keepOld) this.__opts__.tlds = list;
			else this.__opts__.tlds = this.__opts__.tlds.concat(list);
			this.re.set({
				...this.__opts__,
				schema_names: Object.keys(this.__schemas__)
			});
			return this;
		}
		/**
		* Default normalizer (if schema does not define its own).
		*
		* @param match Match to normalize.
		*/
		normalize(match) {
			if (!match.schema) match.url = `http://${match.url}`;
			if (match.schema === "mailto:" && !/^mailto:/i.test(match.url)) match.url = `mailto:${match.url}`;
		}
	};

// ../../node_modules/.pnpm/punycode.js@2.3.1/node_modules/punycode.js/punycode.es6.js
/** Highest positive signed 32-bit float value */
	const maxInt = 2147483647;
	/** Bootstring parameters */
	const base = 36;
	const tMin = 1;
	const tMax = 26;
	const skew = 38;
	const damp = 700;
	const initialBias = 72;
	const initialN = 128;
	const delimiter = "-";
	/** Regular expressions */
	const regexPunycode = /^xn--/;
	const regexNonASCII = /[^\0-\x7F]/;
	const regexSeparators = /[\x2E\u3002\uFF0E\uFF61]/g;
	/** Error messages */
	const errors = {
		"overflow": "Overflow: input needs wider integers to process",
		"not-basic": "Illegal input >= 0x80 (not a basic code point)",
		"invalid-input": "Invalid input"
	};
	/** Convenience shortcuts */
	const baseMinusTMin = 35;
	const floor = Math.floor;
	const stringFromCharCode = String.fromCharCode;
	/**
	* A generic error utility function.
	* @private
	* @param {String} type The error type.
	* @returns {Error} Throws a `RangeError` with the applicable error message.
	*/
	function error(type) {
		throw new RangeError(errors[type]);
	}
	/**
	* A generic `Array#map` utility function.
	* @private
	* @param {Array} array The array to iterate over.
	* @param {Function} callback The function that gets called for every array
	* item.
	* @returns {Array} A new array of values returned by the callback function.
	*/
	function map(array, callback) {
		const result = [];
		let length = array.length;
		while (length--) result[length] = callback(array[length]);
		return result;
	}
	/**
	* A simple `Array#map`-like wrapper to work with domain name strings or email
	* addresses.
	* @private
	* @param {String} domain The domain name or email address.
	* @param {Function} callback The function that gets called for every
	* character.
	* @returns {String} A new string of characters returned by the callback
	* function.
	*/
	function mapDomain(domain, callback) {
		const parts = domain.split("@");
		let result = "";
		if (parts.length > 1) {
			result = parts[0] + "@";
			domain = parts[1];
		}
		domain = domain.replace(regexSeparators, ".");
		const encoded = map(domain.split("."), callback).join(".");
		return result + encoded;
	}
	/**
	* Creates an array containing the numeric code points of each Unicode
	* character in the string. While JavaScript uses UCS-2 internally,
	* this function will convert a pair of surrogate halves (each of which
	* UCS-2 exposes as separate characters) into a single code point,
	* matching UTF-16.
	* @see `punycode.ucs2.encode`
	* @see <https://mathiasbynens.be/notes/javascript-encoding>
	* @memberOf punycode.ucs2
	* @name decode
	* @param {String} string The Unicode input string (UCS-2).
	* @returns {Array} The new array of code points.
	*/
	function ucs2decode(string) {
		const output = [];
		let counter = 0;
		const length = string.length;
		while (counter < length) {
			const value = string.charCodeAt(counter++);
			if (value >= 55296 && value <= 56319 && counter < length) {
				const extra = string.charCodeAt(counter++);
				if ((extra & 64512) == 56320) output.push(((value & 1023) << 10) + (extra & 1023) + 65536);
				else {
					output.push(value);
					counter--;
				}
			} else output.push(value);
		}
		return output;
	}
	/**
	* Creates a string based on an array of numeric code points.
	* @see `punycode.ucs2.decode`
	* @memberOf punycode.ucs2
	* @name encode
	* @param {Array} codePoints The array of numeric code points.
	* @returns {String} The new Unicode string (UCS-2).
	*/
	const ucs2encode = (codePoints) => String.fromCodePoint(...codePoints);
	/**
	* Converts a basic code point into a digit/integer.
	* @see `digitToBasic()`
	* @private
	* @param {Number} codePoint The basic numeric code point value.
	* @returns {Number} The numeric value of a basic code point (for use in
	* representing integers) in the range `0` to `base - 1`, or `base` if
	* the code point does not represent a value.
	*/
	const basicToDigit = function(codePoint) {
		if (codePoint >= 48 && codePoint < 58) return 26 + (codePoint - 48);
		if (codePoint >= 65 && codePoint < 91) return codePoint - 65;
		if (codePoint >= 97 && codePoint < 123) return codePoint - 97;
		return base;
	};
	/**
	* Converts a digit/integer into a basic code point.
	* @see `basicToDigit()`
	* @private
	* @param {Number} digit The numeric value of a basic code point.
	* @returns {Number} The basic code point whose value (when used for
	* representing integers) is `digit`, which needs to be in the range
	* `0` to `base - 1`. If `flag` is non-zero, the uppercase form is
	* used; else, the lowercase form is used. The behavior is undefined
	* if `flag` is non-zero and `digit` has no uppercase form.
	*/
	const digitToBasic = function(digit, flag) {
		return digit + 22 + 75 * (digit < 26) - ((flag != 0) << 5);
	};
	/**
	* Bias adaptation function as per section 3.4 of RFC 3492.
	* https://tools.ietf.org/html/rfc3492#section-3.4
	* @private
	*/
	const adapt = function(delta, numPoints, firstTime) {
		let k = 0;
		delta = firstTime ? floor(delta / damp) : delta >> 1;
		delta += floor(delta / numPoints);
		for (; delta > 455; k += base) delta = floor(delta / baseMinusTMin);
		return floor(k + 36 * delta / (delta + skew));
	};
	/**
	* Converts a Punycode string of ASCII-only symbols to a string of Unicode
	* symbols.
	* @memberOf punycode
	* @param {String} input The Punycode string of ASCII-only symbols.
	* @returns {String} The resulting string of Unicode symbols.
	*/
	const decode = function(input) {
		const output = [];
		const inputLength = input.length;
		let i = 0;
		let n = initialN;
		let bias = initialBias;
		let basic = input.lastIndexOf(delimiter);
		if (basic < 0) basic = 0;
		for (let j = 0; j < basic; ++j) {
			if (input.charCodeAt(j) >= 128) error("not-basic");
			output.push(input.charCodeAt(j));
		}
		for (let index = basic > 0 ? basic + 1 : 0; index < inputLength;) {
			const oldi = i;
			for (let w = 1, k = base;; k += base) {
				if (index >= inputLength) error("invalid-input");
				const digit = basicToDigit(input.charCodeAt(index++));
				if (digit >= base) error("invalid-input");
				if (digit > floor((maxInt - i) / w)) error("overflow");
				i += digit * w;
				const t = k <= bias ? tMin : k >= bias + tMax ? tMax : k - bias;
				if (digit < t) break;
				const baseMinusT = base - t;
				if (w > floor(maxInt / baseMinusT)) error("overflow");
				w *= baseMinusT;
			}
			const out = output.length + 1;
			bias = adapt(i - oldi, out, oldi == 0);
			if (floor(i / out) > maxInt - n) error("overflow");
			n += floor(i / out);
			i %= out;
			output.splice(i++, 0, n);
		}
		return String.fromCodePoint(...output);
	};
	/**
	* Converts a string of Unicode symbols (e.g. a domain name label) to a
	* Punycode string of ASCII-only symbols.
	* @memberOf punycode
	* @param {String} input The string of Unicode symbols.
	* @returns {String} The resulting Punycode string of ASCII-only symbols.
	*/
	const encode = function(input) {
		const output = [];
		input = ucs2decode(input);
		const inputLength = input.length;
		let n = initialN;
		let delta = 0;
		let bias = initialBias;
		for (const currentValue of input) if (currentValue < 128) output.push(stringFromCharCode(currentValue));
		const basicLength = output.length;
		let handledCPCount = basicLength;
		if (basicLength) output.push(delimiter);
		while (handledCPCount < inputLength) {
			let m = maxInt;
			for (const currentValue of input) if (currentValue >= n && currentValue < m) m = currentValue;
			const handledCPCountPlusOne = handledCPCount + 1;
			if (m - n > floor((maxInt - delta) / handledCPCountPlusOne)) error("overflow");
			delta += (m - n) * handledCPCountPlusOne;
			n = m;
			for (const currentValue of input) {
				if (currentValue < n && ++delta > maxInt) error("overflow");
				if (currentValue === n) {
					let q = delta;
					for (let k = base;; k += base) {
						const t = k <= bias ? tMin : k >= bias + tMax ? tMax : k - bias;
						if (q < t) break;
						const qMinusT = q - t;
						const baseMinusT = base - t;
						output.push(stringFromCharCode(digitToBasic(t + qMinusT % baseMinusT, 0)));
						q = floor(qMinusT / baseMinusT);
					}
					output.push(stringFromCharCode(digitToBasic(q, 0)));
					bias = adapt(delta, handledCPCountPlusOne, handledCPCount === basicLength);
					delta = 0;
					++handledCPCount;
				}
			}
			++delta;
			++n;
		}
		return output.join("");
	};
	/**
	* Converts a Punycode string representing a domain name or an email address
	* to Unicode. Only the Punycoded parts of the input will be converted, i.e.
	* it doesn't matter if you call it on a string that has already been
	* converted to Unicode.
	* @memberOf punycode
	* @param {String} input The Punycoded domain name or email address to
	* convert to Unicode.
	* @returns {String} The Unicode representation of the given Punycode
	* string.
	*/
	const toUnicode = function(input) {
		return mapDomain(input, function(string) {
			return regexPunycode.test(string) ? decode(string.slice(4).toLowerCase()) : string;
		});
	};
	/**
	* Converts a Unicode string representing a domain name or an email address to
	* Punycode. Only the non-ASCII parts of the domain name will be converted,
	* i.e. it doesn't matter if you call it with a domain that's already in
	* ASCII.
	* @memberOf punycode
	* @param {String} input The domain name or email address to convert, as a
	* Unicode string.
	* @returns {String} The Punycode representation of the given domain name or
	* email address.
	*/
	const toASCII = function(input) {
		return mapDomain(input, function(string) {
			return regexNonASCII.test(string) ? "xn--" + encode(string) : string;
		});
	};
	/** Define the public API */
	const punycode = {
		/**
		* A string representing the current Punycode.js version number.
		* @memberOf punycode
		* @type String
		*/
		"version": "2.3.1",
		/**
		* An object of methods to convert from JavaScript's internal character
		* representation (UCS-2) to Unicode code points, and back.
		* @see <https://mathiasbynens.be/notes/javascript-encoding>
		* @memberOf punycode
		* @type Object
		*/
		"ucs2": {
			"decode": ucs2decode,
			"encode": ucs2encode
		},
		"decode": decode,
		"encode": encode,
		"toASCII": toASCII,
		"toUnicode": toUnicode
	};

// ../../node_modules/.pnpm/markdown-it@15.0.3/node_modules/markdown-it/dist/markdown-it.mjs
/*! markdown-it 15.0.3 https://github.com/markdown-it/markdown-it @license MIT */
	var __defProp = Object.defineProperty;
	var __exportAll = (all, no_symbols) => {
		let target = {};
		for (var name in all) __defProp(target, name, {
			get: all[name],
			enumerable: true
		});
		if (!no_symbols) __defProp(target, Symbol.toStringTag, { value: "Module" });
		return target;
	};
	/**
	* Common utility functions exposed through `md.utils` for use by plugins.
	*
	* @module md.utils
	*/
	var utils_exports = /* @__PURE__ */ __exportAll({
		arrayReplaceAt: () => arrayReplaceAt,
		asciiTrim: () => asciiTrim,
		callable: () => callable,
		escapeHtml: () => escapeHtml$1,
		escapeRE: () => escapeRE,
		fromCodePoint: () => fromCodePoint,
		isMdAsciiPunct: () => isMdAsciiPunct,
		isPunctChar: () => isPunctChar$1,
		isPunctCharCode: () => isPunctCharCode,
		isSpace: () => isSpace,
		isValidEntityCode: () => isValidEntityCode,
		isWhiteSpace: () => isWhiteSpace$2,
		lib: () => lib,
		normalizeReference: () => normalizeReference,
		unescapeAll: () => unescapeAll,
		unescapeMd: () => unescapeMd
	});
	function callable(cls) {
		const wrapper = function(...args) {
			return Reflect.construct(cls, args, new.target && new.target !== wrapper ? new.target : cls);
		};
		Object.defineProperty(wrapper, "name", { value: cls.name });
		Object.setPrototypeOf(wrapper, cls);
		wrapper.prototype = cls.prototype;
		return wrapper;
	}
	/**
	* Returns a copy of a token array with the token at `pos` replaced by
	* `newElements`. Used to transform token streams without modifying the
	* original array.
	*/
	function arrayReplaceAt(src, pos, newElements) {
		return [].concat(src.slice(0, pos), newElements, src.slice(pos + 1));
	}
	/** Checks whether a code point can be decoded from a numeric HTML entity. */
	function isValidEntityCode(c) {
		if (c >= 55296 && c <= 57343) return false;
		if (c >= 64976 && c <= 65007) return false;
		if ((c & 65535) === 65535 || (c & 65535) === 65534) return false;
		if (c >= 0 && c <= 8) return false;
		if (c === 11) return false;
		if (c >= 14 && c <= 31) return false;
		if (c >= 127 && c <= 159) return false;
		if (c > 1114111) return false;
		return true;
	}
	/**
	* Converts a Unicode code point to a string, like `String.fromCodePoint()`,
	* but does not throw for invalid input.
	*/
	function fromCodePoint(c) {
		if (c > 65535) {
			c -= 65536;
			const surrogate1 = 55296 + (c >> 10);
			const surrogate2 = 56320 + (c & 1023);
			return String.fromCharCode(surrogate1, surrogate2);
		}
		return String.fromCharCode(c);
	}
	var UNESCAPE_MD_RE = /\\([!"#$%&'()*+,\-./:;<=>?@[\\\]^_`{|}~])/g;
	var UNESCAPE_ALL_RE = new RegExp(`${UNESCAPE_MD_RE.source}|${/&([a-z#][a-z0-9]{1,31});/gi.source}`, "gi");
	var DIGITAL_ENTITY_TEST_RE = /^#((?:x[a-f0-9]{1,8}|[0-9]{1,8}))$/i;
	function replaceEntityPattern(match, name) {
		if (name.charCodeAt(0) === 35 && DIGITAL_ENTITY_TEST_RE.test(name)) {
			const code = name[1].toLowerCase() === "x" ? parseInt(name.slice(2), 16) : parseInt(name.slice(1), 10);
			if (isValidEntityCode(code)) return fromCodePoint(code);
			return match;
		}
		const decoded = decodeHTMLStrict(match);
		if (decoded !== match) return decoded;
		return match;
	}
	/** Decodes Markdown backslash escapes. */
	function unescapeMd(str) {
		if (str.indexOf("\\") < 0) return str;
		return str.replace(UNESCAPE_MD_RE, "$1");
	}
	/**
	* Decodes Markdown backslash escapes and HTML character references in link
	* destinations, link titles, and fenced code info strings.
	*/
	function unescapeAll(str) {
		if (str.indexOf("\\") < 0 && str.indexOf("&") < 0) return str;
		return str.replace(UNESCAPE_ALL_RE, function(match, escaped, entity) {
			if (escaped) return escaped;
			return replaceEntityPattern(match, entity);
		});
	}
	var HTML_ESCAPE_TEST_RE = /[&<>"]/;
	var HTML_ESCAPE_REPLACE_RE = /[&<>"]/g;
	var HTML_REPLACEMENTS = {
		"&": "&amp;",
		"<": "&lt;",
		">": "&gt;",
		"\"": "&quot;"
	};
	function replaceUnsafeChar(ch) {
		return HTML_REPLACEMENTS[ch];
	}
	/** Escapes HTML special characters in a string. */
	function escapeHtml$1(str) {
		if (HTML_ESCAPE_TEST_RE.test(str)) return str.replace(HTML_ESCAPE_REPLACE_RE, replaceUnsafeChar);
		return str;
	}
	var REGEXP_ESCAPE_RE = /[.?*+^$[\]\\(){}|-]/g;
	/** Escapes regular expression metacharacters in a string. */
	function escapeRE(str) {
		return str.replace(REGEXP_ESCAPE_RE, "\\$&");
	}
	/** Checks whether a character code is an ASCII space or tab. */
	function isSpace(code) {
		switch (code) {
			case 9:
			case 32: return true;
		}
		return false;
	}
	/**
	* Checks whether a character code is whitespace recognized by Markdown.
	*
	* Matches the Unicode `Zs` category or `\t`, `\f`, `\v`, `\r`, `\n`.
	*/
	function isWhiteSpace$2(code) {
		if (code >= 8192 && code <= 8202) return true;
		switch (code) {
			case 9:
			case 10:
			case 11:
			case 12:
			case 13:
			case 32:
			case 160:
			case 5760:
			case 8239:
			case 8287:
			case 12288: return true;
		}
		return false;
	}
	/**
	* Checks whether a character is Unicode punctuation or a symbol.
	*
	* Does not support astral characters.
	*/
	function isPunctChar$1(ch) {
		return P.test(ch) || S.test(ch);
	}
	/** Checks whether a Unicode code point is punctuation or a symbol. */
	function isPunctCharCode(code) {
		return isPunctChar$1(fromCodePoint(code));
	}
	/**
	* Markdown ASCII punctuation characters.
	*
	*     !, ", #, $, %, &, ', (, ), *, +, ,, -, ., /, :, ;, <, =, >, ?, @,
	*     [, \, ], ^, _, `, {, |, }, or ~
	*
	* http://spec.commonmark.org/0.15/#ascii-punctuation-character
	*
	* Don't confuse with Unicode punctuation. It lacks some characters in the
	* ASCII range.
	*/
	function isMdAsciiPunct(ch) {
		switch (ch) {
			case 33:
			case 34:
			case 35:
			case 36:
			case 37:
			case 38:
			case 39:
			case 40:
			case 41:
			case 42:
			case 43:
			case 44:
			case 45:
			case 46:
			case 47:
			case 58:
			case 59:
			case 60:
			case 61:
			case 62:
			case 63:
			case 64:
			case 91:
			case 92:
			case 93:
			case 94:
			case 95:
			case 96:
			case 123:
			case 124:
			case 125:
			case 126: return true;
			default: return false;
		}
	}
	/** Normalizes `[reference labels]` for case-insensitive lookup. */
	function normalizeReference(str) {
		str = str.trim().replace(/\s+/g, " ");
		return str.toLowerCase().toUpperCase();
	}
	function isAsciiTrimmable(c) {
		return c === 32 || c === 9 || c === 10 || c === 13;
	}
	/**
	* "Light" `.trim()` for blocks (headings, paragraphs), where Unicode spaces
	* should be preserved.
	*/
	function asciiTrim(str) {
		let start = 0;
		for (; start < str.length; start++) if (!isAsciiTrimmable(str.charCodeAt(start))) break;
		let end = str.length - 1;
		for (; end >= start; end--) if (!isAsciiTrimmable(str.charCodeAt(end))) break;
		return str.slice(start, end + 1);
	}
	/**
	* Libraries commonly used by markdown-it and its plugins, re-exported to
	* reduce duplicate dependencies in browser bundles.
	*/
	var lib = {
		mdurl: mdurl_exports,
		ucmicro: build_exports
	};
	/** Finds the end of a link or image label (`[label]`). */
	function parseLinkLabel(state, start, disableNested) {
		let level, found, marker, prevPos;
		const max = state.posMax;
		const oldPos = state.pos;
		state.pos = start + 1;
		level = 1;
		while (state.pos < max) {
			marker = state.src.charCodeAt(state.pos);
			if (marker === 93) {
				level--;
				if (level === 0) {
					found = true;
					break;
				}
			}
			prevPos = state.pos;
			state.md.inline.skipToken(state);
			if (marker === 91) {
				if (prevPos === state.pos - 1) level++;
				else if (disableNested) {
					state.pos = oldPos;
					return -1;
				}
			}
		}
		let labelEnd = -1;
		if (found) labelEnd = state.pos;
		state.pos = oldPos;
		return labelEnd;
	}
	/** Parses the destination in `[label](destination "title")`. */
	function parseLinkDestination(str, start, max) {
		let code;
		let pos = start;
		const result = {
			ok: false,
			pos: 0,
			str: ""
		};
		if (str.charCodeAt(pos) === 60) {
			pos++;
			while (pos < max) {
				code = str.charCodeAt(pos);
				if (code === 10) return result;
				if (code === 60) return result;
				if (code === 62) {
					result.pos = pos + 1;
					result.str = unescapeAll(str.slice(start + 1, pos));
					result.ok = true;
					return result;
				}
				if (code === 92 && pos + 1 < max) {
					pos += 2;
					continue;
				}
				pos++;
			}
			return result;
		}
		let level = 0;
		while (pos < max) {
			code = str.charCodeAt(pos);
			if (code === 32) break;
			if (code < 32 || code === 127) break;
			if (code === 92 && pos + 1 < max) {
				if (str.charCodeAt(pos + 1) === 32) {
					pos++;
					continue;
				}
				pos += 2;
				continue;
			}
			if (code === 40) {
				level++;
				if (level > 32) return result;
			}
			if (code === 41) {
				if (level === 0) break;
				level--;
			}
			pos++;
		}
		if (start === pos) return result;
		if (level !== 0) return result;
		result.str = unescapeAll(str.slice(start, pos));
		result.pos = pos;
		result.ok = true;
		return result;
	}
	/**
	* Parses the optional title in `[label](destination "title")` or
	* `[label]: destination "title"`.
	*
	* `prev_state` continues a reference title on the next source line.
	*/
	function parseLinkTitle(str, start, max, prev_state) {
		let code;
		let pos = start;
		const state = {
			ok: false,
			can_continue: false,
			pos: 0,
			str: "",
			marker: 0
		};
		if (prev_state) {
			state.str = prev_state.str;
			state.marker = prev_state.marker;
		} else {
			if (pos >= max) return state;
			let marker = str.charCodeAt(pos);
			if (marker !== 34 && marker !== 39 && marker !== 40) return state;
			start++;
			pos++;
			if (marker === 40) marker = 41;
			state.marker = marker;
		}
		while (pos < max) {
			code = str.charCodeAt(pos);
			if (code === state.marker) {
				state.pos = pos + 1;
				state.str += unescapeAll(str.slice(start, pos));
				state.ok = true;
				return state;
			} else if (code === 40 && state.marker === 41) return state;
			else if (code === 92 && pos + 1 < max) pos++;
			pos++;
		}
		state.can_continue = true;
		state.str += unescapeAll(str.slice(start, pos));
		return state;
	}
	/**
	* Functions used to parse links and images, split out of parser rules because
	* of their size.
	*
	* @module md.helpers
	*/
	var helpers_exports = /* @__PURE__ */ __exportAll({
		parseLinkDestination: () => parseLinkDestination,
		parseLinkLabel: () => parseLinkLabel,
		parseLinkTitle: () => parseLinkTitle
	});
	function _typeof(o) {
		"@babel/helpers - typeof";
		return _typeof = "function" == typeof Symbol && "symbol" == typeof Symbol.iterator ? function(o) {
			return typeof o;
		} : function(o) {
			return o && "function" == typeof Symbol && o.constructor === Symbol && o !== Symbol.prototype ? "symbol" : typeof o;
		}, _typeof(o);
	}
	function toPrimitive(t, r) {
		if ("object" != _typeof(t) || !t) return t;
		var e = t[Symbol.toPrimitive];
		if (void 0 !== e) {
			var i = e.call(t, r || "default");
			if ("object" != _typeof(i)) return i;
			throw new TypeError("@@toPrimitive must return a primitive value.");
		}
		return ("string" === r ? String : Number)(t);
	}
	function toPropertyKey(t) {
		var i = toPrimitive(t, "string");
		return "symbol" == _typeof(i) ? i : i + "";
	}
	function _defineProperty(e, r, t) {
		return (r = toPropertyKey(r)) in e ? Object.defineProperty(e, r, {
			value: t,
			enumerable: !0,
			configurable: !0,
			writable: !0
		}) : e[r] = t, e;
	}
	/**
	* Represents one item in the parsed token stream, storing parsed data and
	* providing helpers for managing HTML attributes.
	*/
	var Token = class {
		constructor(type, tag, nesting) {
			_defineProperty(
				this,
				/**
				* Source map info. Format: `[ line_begin, line_end ]`
				*/
				"map",
				null
			);
			_defineProperty(
				this,
				/**
				* nesting level, the same as `state.level`
				*/
				"level",
				0
			);
			_defineProperty(
				this,
				/**
				* An array of child nodes (inline and img tokens)
				*/
				"children",
				null
			);
			_defineProperty(
				this,
				/**
				* In a case of self-closing tag (code, html, fence, etc.),
				* it has contents of this tag.
				*/
				"content",
				""
			);
			_defineProperty(
				this,
				/**
				* '*' or '_' for emphasis, fence string for fence, etc.
				*/
				"markup",
				""
			);
			_defineProperty(
				this,
				/**
				* Additional information:
				*
				* - Info string for "fence" tokens
				* - The value "auto" for autolink "link_open" and "link_close" tokens
				* - The string value of the item marker for ordered-list "list_item_open" tokens
				*/
				"info",
				""
			);
			_defineProperty(
				this,
				/**
				* True for block-level tokens, false for inline tokens.
				* Used in renderer to calculate line breaks
				*/
				"block",
				false
			);
			_defineProperty(
				this,
				/**
				* If it's true, ignore this element when rendering. Used for tight lists
				* to hide paragraphs.
				*/
				"hidden",
				false
			);
			this.type = type;
			this.tag = tag;
			this.attrs = null;
			this.nesting = nesting;
			this.meta = null;
		}
		/**
		* Search attribute index by name.
		*/
		attrIndex(name) {
			if (!this.attrs) return -1;
			const attrs = this.attrs;
			for (let i = 0, len = attrs.length; i < len; i++) if (attrs[i][0] === name) return i;
			return -1;
		}
		/**
		* Add `[ name, value ]` attribute to list. Init attrs if necessary
		*/
		attrPush(attrData) {
			if (this.attrs) this.attrs.push(attrData);
			else this.attrs = [attrData];
		}
		/**
		* Set `name` attribute to `value`. Override old value if exists.
		*/
		attrSet(name, value) {
			const idx = this.attrIndex(name);
			const attrData = [name, value];
			if (idx < 0) this.attrPush(attrData);
			else this.attrs[idx] = attrData;
		}
		/**
		* Get the value of attribute `name`, or null if it does not exist.
		*/
		attrGet(name) {
			const idx = this.attrIndex(name);
			let value = null;
			if (idx >= 0) value = this.attrs[idx][1];
			return value;
		}
		/**
		* Join value to existing attribute via space. Or create new attribute if not
		* exists. Useful to operate with token classes.
		*/
		attrJoin(name, value) {
			const idx = this.attrIndex(name);
			if (idx < 0) this.attrPush([name, value]);
			else this.attrs[idx][1] = `${this.attrs[idx][1]} ${value}`;
		}
	};
	/**
	* Helper class, used by {@link MarkdownIt.core}, {@link MarkdownIt.block} and
	* {@link MarkdownIt.inline} to manage sequences of functions (rules):
	*
	* - keep rules in defined order
	* - assign the name to each rule
	* - enable/disable rules
	* - add/replace rules
	* - allow assign rules to additional named chains (in the same)
	* - cacheing lists of active rules
	*
	* You will not need use this class directly until write plugins. For simple
	* rules control use {@link MarkdownIt.disable}, {@link MarkdownIt.enable} and
	* {@link MarkdownIt.use}.
	*/
	var Ruler$1 = class {
		constructor() {
			_defineProperty(
				this,
				/** @internal */
				"__rules__",
				[]
			);
			_defineProperty(
				this,
				/** @internal */
				"__cache__",
				null
			);
		}
		/** @internal */
		__find__(name) {
			for (let i = 0; i < this.__rules__.length; i++) if (this.__rules__[i].name === name) return i;
			return -1;
		}
		/** @internal */
		__compile__() {
			const chains = /* @__PURE__ */ new Set();
			this.__rules__.forEach((rule) => {
				if (!rule.enabled) return;
				rule.alt.forEach((altName) => {
					if (altName) chains.add(altName);
				});
			});
			this.__cache__ = Object.create(null);
			this.__cache__[""] = [];
			this.__rules__.forEach((rule) => {
				if (rule.enabled) this.__cache__[""].push(rule.fn);
			});
			chains.forEach((chain) => {
				this.__cache__[chain] = [];
				this.__rules__.forEach((rule) => {
					if (rule.enabled && rule.alt.indexOf(chain) >= 0) this.__cache__[chain].push(rule.fn);
				});
			});
		}
		/**
		* Replace rule by name with new function & options. Throws error if name not
		* found.
		*
		* @example Replace existing typographer replacement rule with new one
		* ```javascript
		* import MarkdownIt from 'markdown-it'
		* const md = new MarkdownIt()
		*
		* md.core.ruler.at('replacements', function replace(state) {
		*   //...
		* });
		* ```
		*/
		at(name, fn, options = {}) {
			const index = this.__find__(name);
			if (index === -1) throw new Error(`Parser rule not found: ${name}`);
			this.__rules__[index].fn = fn;
			this.__rules__[index].alt = options.alt || [];
			this.__cache__ = null;
		}
		/**
		* Add new rule to chain before one with given name. See also
		* {@link Ruler.after}, {@link Ruler.push}.
		*
		* @example
		* ```javascript
		* import MarkdownIt from 'markdown-it'
		* const md = new MarkdownIt()
		*
		* md.block.ruler.before('paragraph', 'my_rule', function replace(state) {
		*   //...
		* });
		* ```
		*/
		before(beforeName, ruleName, fn, options = {}) {
			const index = this.__find__(beforeName);
			if (index === -1) throw new Error(`Parser rule not found: ${beforeName}`);
			this.__rules__.splice(index, 0, {
				name: ruleName,
				enabled: true,
				fn,
				alt: options.alt || []
			});
			this.__cache__ = null;
		}
		/**
		* Add new rule to chain after one with given name. See also
		* {@link Ruler.before}, {@link Ruler.push}.
		*
		* @example
		* ```javascript
		* import MarkdownIt from 'markdown-it'
		* const md = new MarkdownIt()
		*
		* md.inline.ruler.after('text', 'my_rule', function replace(state) {
		*   //...
		* });
		* ```
		*/
		after(afterName, ruleName, fn, options = {}) {
			const index = this.__find__(afterName);
			if (index === -1) throw new Error(`Parser rule not found: ${afterName}`);
			this.__rules__.splice(index + 1, 0, {
				name: ruleName,
				enabled: true,
				fn,
				alt: options.alt || []
			});
			this.__cache__ = null;
		}
		/**
		* Push new rule to the end of chain. See also
		* {@link Ruler.before}, {@link Ruler.after}.
		*
		* @example
		* ```javascript
		* import MarkdownIt from 'markdown-it'
		* const md = new MarkdownIt()
		*
		* md.core.ruler.push('my_rule', function replace(state) {
		*   //...
		* });
		* ```
		*/
		push(ruleName, fn, options = {}) {
			this.__rules__.push({
				name: ruleName,
				enabled: true,
				fn,
				alt: options.alt || []
			});
			this.__cache__ = null;
		}
		/**
		* Enable rules with given names. If any rule name not found - throw Error.
		* Errors can be disabled by second param.
		*
		* See also {@link Ruler.disable}, {@link Ruler.enableOnly}.
		*
		* Returns list of found rule names (if no exception happened).
		*/
		enable(list, ignoreInvalid = false) {
			if (!Array.isArray(list)) list = [list];
			const result = [];
			list.forEach((name) => {
				const idx = this.__find__(name);
				if (idx < 0) {
					if (ignoreInvalid) return;
					throw new Error(`Rules manager: invalid rule name ${name}`);
				}
				this.__rules__[idx].enabled = true;
				result.push(name);
			});
			this.__cache__ = null;
			return result;
		}
		/**
		* Enable rules with given names, and disable everything else. If any rule name
		* not found - throw Error. Errors can be disabled by second param.
		*
		* See also {@link Ruler.disable}, {@link Ruler.enable}.
		*/
		enableOnly(list, ignoreInvalid = false) {
			if (!Array.isArray(list)) list = [list];
			this.__rules__.forEach((rule) => {
				rule.enabled = false;
			});
			this.enable(list, ignoreInvalid);
		}
		/**
		* Disable rules with given names. If any rule name not found - throw Error.
		* Errors can be disabled by second param.
		*
		* See also {@link Ruler.enable}, {@link Ruler.enableOnly}.
		*
		* Returns list of found rule names (if no exception happened).
		*/
		disable(list, ignoreInvalid = false) {
			if (!Array.isArray(list)) list = [list];
			const result = [];
			list.forEach((name) => {
				const idx = this.__find__(name);
				if (idx < 0) {
					if (ignoreInvalid) return;
					throw new Error(`Rules manager: invalid rule name ${name}`);
				}
				this.__rules__[idx].enabled = false;
				result.push(name);
			});
			this.__cache__ = null;
			return result;
		}
		/**
		* Return array of active functions (rules) for given chain name. It analyzes
		* rules configuration, compiles caches if not exists and returns result.
		*
		* Default chain name is `''` (empty string). It can't be skipped. That's
		* done intentionally, to keep signature monomorphic for high speed.
		*/
		getRules(chainName) {
			if (!this.__cache__) this.__compile__();
			return this.__cache__[chainName] || [];
		}
	};
	var default_rules = {};
	default_rules.code_inline = function(tokens, idx, options, env, slf) {
		const token = tokens[idx];
		return `<code${slf.renderAttrs(token)}>${escapeHtml$1(token.content)}</code>`;
	};
	default_rules.code_block = function(tokens, idx, options, env, slf) {
		const token = tokens[idx];
		return `<pre${slf.renderAttrs(token)}><code>${escapeHtml$1(tokens[idx].content)}</code></pre>\n`;
	};
	default_rules.fence = function(tokens, idx, options, env, slf) {
		const token = tokens[idx];
		const info = token.info ? unescapeAll(token.info).trim() : "";
		let langName = "";
		let langAttrs = "";
		if (info) {
			const arr = info.split(/(\s+)/g);
			langName = arr[0];
			langAttrs = arr.slice(2).join("");
		}
		let highlighted;
		if (options.highlight) highlighted = options.highlight(token.content, langName, langAttrs) || escapeHtml$1(token.content);
		else highlighted = escapeHtml$1(token.content);
		if (highlighted.indexOf("<pre") === 0) return highlighted + "\n";
		if (info) {
			const i = token.attrIndex("class");
			const tmpAttrs = token.attrs ? token.attrs.slice() : [];
			if (i < 0) tmpAttrs.push(["class", `${options.langPrefix}${langName}`]);
			else {
				tmpAttrs[i] = [tmpAttrs[i][0], tmpAttrs[i][1]];
				tmpAttrs[i][1] += ` ${options.langPrefix}${langName}`;
			}
			const tmpToken = { attrs: tmpAttrs };
			return `<pre><code${slf.renderAttrs(tmpToken)}>${highlighted}</code></pre>\n`;
		}
		return `<pre><code${slf.renderAttrs(token)}>${highlighted}</code></pre>\n`;
	};
	default_rules.image = function(tokens, idx, options, env, slf) {
		const token = tokens[idx];
		token.attrs[token.attrIndex("alt")][1] = slf.renderInlineAsText(token.children, options, env);
		return slf.renderToken(tokens, idx, options);
	};
	default_rules.hardbreak = function(tokens, idx, options) {
		return options.xhtmlOut ? "<br />\n" : "<br>\n";
	};
	default_rules.softbreak = function(tokens, idx, options) {
		return options.breaks ? options.xhtmlOut ? "<br />\n" : "<br>\n" : "\n";
	};
	default_rules.text = function(tokens, idx) {
		return escapeHtml$1(tokens[idx].content);
	};
	default_rules.html_block = function(tokens, idx) {
		return tokens[idx].content;
	};
	default_rules.html_inline = function(tokens, idx) {
		return tokens[idx].content;
	};
	/**
	* Generates HTML from parsed token stream. Each instance has independent
	* copy of rules. Those can be rewritten with ease. Also, you can add new
	* rules if you create plugin and adds new token types.
	*
	* Creates new renderer instance and fills {@link Renderer.rules} with defaults.
	*/
	var Renderer = class {
		constructor() {
			_defineProperty(
				this,
				/**
				* Contains render rules for tokens. Can be updated and extended.
				*
				* See [source code](https://github.com/markdown-it/markdown-it/blob/master/src/renderer.ts)
				* for more details and examples.
				*
				* @example Custom render rules
				* ```javascript
				* import MarkdownIt from 'markdown-it'
				* const md = new MarkdownIt()
				*
				* md.renderer.rules.strong_open  = function () { return '<b>'; };
				* md.renderer.rules.strong_close = function () { return '</b>'; };
				*
				* const result = md.renderInline(...);
				* ```
				*
				* @example Each rule is called as independent static function with fixed signature
				* ```javascript
				* function my_token_render(tokens, idx, options, env, renderer) {
				*   // ...
				*   return renderedHTML;
				* }
				* ```
				*/
				"rules",
				Object.assign({}, default_rules)
			);
		}
		/**
		* Render token attributes to string.
		*/
		renderAttrs(token) {
			let i, l, result;
			if (!token.attrs) return "";
			result = "";
			for (i = 0, l = token.attrs.length; i < l; i++) result += ` ${escapeHtml$1(token.attrs[i][0])}="${escapeHtml$1(String(token.attrs[i][1]))}"`;
			return result;
		}
		/**
		* Default token renderer. Can be overriden by custom function
		* in {@link Renderer.rules}.
		*/
		renderToken(tokens, idx, options) {
			const token = tokens[idx];
			let result = "";
			if (token.hidden) return "";
			let prev = idx - 1;
			while (prev >= 0 && tokens[prev].hidden && tokens[prev].nesting === 0) prev--;
			if (token.block && token.nesting !== -1 && prev >= 0 && tokens[prev].hidden && tokens[prev].nesting === -1) result += "\n";
			result += (token.nesting === -1 ? "</" : "<") + token.tag;
			result += this.renderAttrs(token);
			if (token.nesting === 0 && options.xhtmlOut) result += " /";
			let needLf = false;
			if (token.block) {
				needLf = true;
				if (token.nesting === 1) {
					let next = idx + 1;
					while (next < tokens.length && tokens[next].hidden && tokens[next].nesting === 0) next++;
					if (next < tokens.length) {
						const nextToken = tokens[next];
						if (nextToken.type === "inline" || nextToken.hidden) needLf = false;
						else if (nextToken.nesting === -1 && nextToken.tag === token.tag) needLf = false;
					}
				}
			}
			result += needLf ? ">\n" : ">";
			return result;
		}
		/**
		* The same as {@link Renderer.render}, but for single token of `inline` type.
		*/
		renderInline(tokens, options, env) {
			let result = "";
			const rules = this.rules;
			for (let i = 0, len = tokens.length; i < len; i++) {
				const type = tokens[i].type;
				if (typeof rules[type] !== "undefined") result += rules[type](tokens, i, options, env, this);
				else result += this.renderToken(tokens, i, options);
			}
			return result;
		}
		/**
		* Special kludge for image `alt` attributes to conform CommonMark spec.
		* Don't try to use it! Spec requires to show `alt` content with stripped markup,
		* instead of simple escaping.
		*/
		renderInlineAsText(tokens, options, env) {
			let result = "";
			for (let i = 0, len = tokens.length; i < len; i++) switch (tokens[i].type) {
				case "text":
				case "code_inline":
					result += tokens[i].content;
					break;
				case "image":
					result += this.renderInlineAsText(tokens[i].children, options, env);
					break;
				case "html_inline":
				case "html_block":
					result += tokens[i].content;
					break;
				case "softbreak":
				case "hardbreak": result += "\n";
			}
			return result;
		}
		/**
		* Takes token stream and generates HTML. Probably, you will never need to call
		* this method directly.
		*/
		render(tokens, options, env) {
			let result = "";
			const rules = this.rules;
			for (let i = 0, len = tokens.length; i < len; i++) {
				const type = tokens[i].type;
				if (type === "inline") result += this.renderInline(tokens[i].children, options, env);
				else if (typeof rules[type] !== "undefined") result += rules[type](tokens, i, options, env, this);
				else result += this.renderToken(tokens, i, options);
			}
			return result;
		}
	};
	/** Mutable state passed through the core rules chain. */
	var StateCore = class {
		constructor(src, md, env) {
			_defineProperty(this, "tokens", []);
			_defineProperty(this, "inlineMode", false);
			_defineProperty(this, "Token", Token);
			this.src = src;
			this.env = env;
			this.md = md;
		}
	};
	var UNNORMALIZED_NEWLINE_RE = /\r\n?/g;
	var NULL_RE = /\0/g;
	function normalize$1(state) {
		let str;
		str = state.src.replace(UNNORMALIZED_NEWLINE_RE, "\n");
		str = str.replace(NULL_RE, "�");
		state.src = str;
	}
	function block(state) {
		let token;
		if (state.inlineMode) {
			token = new state.Token("inline", "", 0);
			token.content = state.src;
			token.map = [0, 1];
			token.children = [];
			state.tokens.push(token);
		} else state.md.block.parse(state.src, state.md, state.env, state.tokens);
	}
	function strip_references(state) {
		const tokens = state.tokens;
		let last = 0;
		for (let curr = 0; curr < tokens.length; curr++) {
			if (tokens[curr].type === "reference_definition") continue;
			if (curr !== last) tokens[last] = tokens[curr];
			last++;
		}
		if (tokens.length !== last) tokens.length = last;
	}
	function inline(state) {
		const tokens = state.tokens;
		for (let i = 0, l = tokens.length; i < l; i++) {
			const tok = tokens[i];
			if (tok.type === "inline") state.md.inline.parse(tok.content, state.md, state.env, tok.children);
		}
	}
	function isLinkOpen$1(str) {
		return /^<a[>\s]/i.test(str);
	}
	function isLinkClose$1(str) {
		return /^<\/a\s*>/i.test(str);
	}
	function linkify$1(state) {
		const blockTokens = state.tokens;
		if (!state.md.options.linkify) return;
		for (let j = 0, l = blockTokens.length; j < l; j++) {
			if (blockTokens[j].type !== "inline" || !state.md.linkify.test(blockTokens[j].content)) continue;
			const tokens = blockTokens[j].children;
			const replacements = [];
			let htmlLinkLevel = 0;
			for (let i = tokens.length - 1; i >= 0; i--) {
				const currentToken = tokens[i];
				if (currentToken.type === "link_close") {
					i--;
					while (tokens[i].level !== currentToken.level && tokens[i].type !== "link_open") i--;
					continue;
				}
				if (currentToken.type === "html_inline") {
					if (isLinkOpen$1(currentToken.content) && htmlLinkLevel > 0) htmlLinkLevel--;
					if (isLinkClose$1(currentToken.content)) htmlLinkLevel++;
				}
				if (htmlLinkLevel > 0) continue;
				if (currentToken.type === "text" && state.md.linkify.test(currentToken.content)) {
					const text = currentToken.content;
					let links = state.md.linkify.match(text);
					const nodes = [];
					let level = currentToken.level;
					let lastPos = 0;
					if (links.length > 0 && links[0].index === 0 && i > 0 && tokens[i - 1].type === "text_special") links = links.slice(1);
					for (let ln = 0; ln < links.length; ln++) {
						const url = links[ln].url;
						const fullUrl = state.md.normalizeLink(url);
						if (!state.md.validateLink(fullUrl)) continue;
						let urlText = links[ln].text;
						if (!links[ln].schema) urlText = state.md.normalizeLinkText(`http://${urlText}`).replace(/^http:\/\//, "");
						else if (links[ln].schema === "mailto:" && !/^mailto:/i.test(urlText)) urlText = state.md.normalizeLinkText(`mailto:${urlText}`).replace(/^mailto:/, "");
						else urlText = state.md.normalizeLinkText(urlText);
						const pos = links[ln].index;
						if (pos > lastPos) {
							const token = new state.Token("text", "", 0);
							token.content = text.slice(lastPos, pos);
							token.level = level;
							nodes.push(token);
						}
						const token_o = new state.Token("link_open", "a", 1);
						token_o.attrs = [["href", fullUrl]];
						token_o.level = level++;
						token_o.markup = "linkify";
						token_o.info = "auto";
						nodes.push(token_o);
						const token_t = new state.Token("text", "", 0);
						token_t.content = urlText;
						token_t.level = level;
						nodes.push(token_t);
						const token_c = new state.Token("link_close", "a", -1);
						token_c.level = --level;
						token_c.markup = "linkify";
						token_c.info = "auto";
						nodes.push(token_c);
						lastPos = links[ln].lastIndex;
					}
					if (lastPos < text.length) {
						const token = new state.Token("text", "", 0);
						token.content = text.slice(lastPos);
						token.level = level;
						nodes.push(token);
					}
					replacements.push({
						index: i,
						nodes
					});
				}
			}
			if (replacements.length > 0) {
				let newTokensLength = tokens.length;
				for (const replacement of replacements) newTokensLength += replacement.nodes.length - 1;
				const newTokens = new Array(newTokensLength);
				let replacementIndex = 0;
				let newTokenIndex = 0;
				replacements.reverse();
				for (let i = 0; i < tokens.length; i++) {
					const replacement = replacements[replacementIndex];
					if ((replacement === null || replacement === void 0 ? void 0 : replacement.index) === i) {
						for (const node of replacement.nodes) newTokens[newTokenIndex++] = node;
						replacementIndex++;
					} else newTokens[newTokenIndex++] = tokens[i];
				}
				blockTokens[j].children = newTokens;
			}
		}
	}
	var RARE_RE$1 = /\+-|\.\.|\?\?\?\?|!!!!|,,|--/;
	var SCOPED_ABBR_TEST_RE = /\((c|tm|r)\)/i;
	var SCOPED_ABBR_RE$1 = /\((c|tm|r)\)/gi;
	var SCOPED_ABBR$1 = {
		c: "©",
		r: "®",
		tm: "™"
	};
	function replaceFn$1(match, name) {
		return SCOPED_ABBR$1[name.toLowerCase()];
	}
	function replace_scoped(inlineTokens) {
		let inside_autolink = 0;
		for (let i = inlineTokens.length - 1; i >= 0; i--) {
			const token = inlineTokens[i];
			if (token.type === "text" && !inside_autolink) token.content = token.content.replace(SCOPED_ABBR_RE$1, replaceFn$1);
			if (token.type === "link_open" && token.info === "auto") inside_autolink--;
			if (token.type === "link_close" && token.info === "auto") inside_autolink++;
		}
	}
	function replace_rare(inlineTokens) {
		let inside_autolink = 0;
		for (let i = inlineTokens.length - 1; i >= 0; i--) {
			const token = inlineTokens[i];
			if (token.type === "text" && !inside_autolink) {
				if (RARE_RE$1.test(token.content)) token.content = token.content.replace(/\+-/g, "±").replace(/\.{2,}/g, "…").replace(/([?!])…/g, "$1..").replace(/([?!]){4,}/g, "$1$1$1").replace(/,{2,}/g, ",").replace(/(^|[^-])---(?=[^-]|$)/gm, "$1—").replace(/(^|\s)--(?=\s|$)/gm, "$1–").replace(/(^|[^-\s])--(?=[^-\s]|$)/gm, "$1–");
			}
			if (token.type === "link_open" && token.info === "auto") inside_autolink--;
			if (token.type === "link_close" && token.info === "auto") inside_autolink++;
		}
	}
	function replace$1(state) {
		let blkIdx;
		if (!state.md.options.typographer) return;
		for (blkIdx = state.tokens.length - 1; blkIdx >= 0; blkIdx--) {
			if (state.tokens[blkIdx].type !== "inline") continue;
			if (SCOPED_ABBR_TEST_RE.test(state.tokens[blkIdx].content)) replace_scoped(state.tokens[blkIdx].children);
			if (RARE_RE$1.test(state.tokens[blkIdx].content)) replace_rare(state.tokens[blkIdx].children);
		}
	}
	var QUOTE_TEST_RE = /['"]/;
	var QUOTE_RE = /['"]/g;
	var APOSTROPHE = "’";
	var MAX_OPENERS = 1e3;
	function truncateStack(stack, heads, length) {
		while (stack.length > length) {
			const item = stack.pop();
			if (item.isSingleQuote) heads.single = item.prevSameQuoteIdx;
			else heads.double = item.prevSameQuoteIdx;
		}
	}
	function addReplacement(replacements, tokenIdx, pos, ch) {
		if (!replacements[tokenIdx]) replacements[tokenIdx] = [];
		replacements[tokenIdx].push({
			pos,
			ch
		});
	}
	function applyReplacements(str, replacements) {
		let result = "";
		let lastPos = 0;
		replacements.sort((a, b) => a.pos - b.pos);
		for (let i = 0; i < replacements.length; i++) {
			const replacement = replacements[i];
			result += str.slice(lastPos, replacement.pos) + replacement.ch;
			lastPos = replacement.pos + 1;
		}
		return result + str.slice(lastPos);
	}
	function process_inlines(tokens, state) {
		let j;
		const stack = [];
		const heads = {
			single: -1,
			double: -1
		};
		const replacements = {};
		for (let i = 0; i < tokens.length; i++) {
			const token = tokens[i];
			const thisLevel = tokens[i].level;
			for (j = stack.length - 1; j >= 0; j--) if (stack[j].level <= thisLevel) break;
			truncateStack(stack, heads, j + 1);
			if (token.type !== "text") continue;
			const text = token.content;
			let pos = 0;
			const max = text.length;
			OUTER: while (pos < max) {
				QUOTE_RE.lastIndex = pos;
				const t = QUOTE_RE.exec(text);
				if (!t) break;
				let canOpen = true;
				let canClose = true;
				pos = t.index + 1;
				const isSingle = t[0] === "'";
				let lastChar = 32;
				if (t.index - 1 >= 0) lastChar = text.charCodeAt(t.index - 1);
				else for (j = i - 1; j >= 0; j--) {
					if (tokens[j].type === "softbreak" || tokens[j].type === "hardbreak") break;
					if (!tokens[j].content) continue;
					lastChar = tokens[j].content.charCodeAt(tokens[j].content.length - 1);
					break;
				}
				let nextChar = 32;
				if (pos < max) nextChar = text.charCodeAt(pos);
				else for (j = i + 1; j < tokens.length; j++) {
					if (tokens[j].type === "softbreak" || tokens[j].type === "hardbreak") break;
					if (!tokens[j].content) continue;
					nextChar = tokens[j].content.charCodeAt(0);
					break;
				}
				const isLastPunctChar = isMdAsciiPunct(lastChar) || isPunctCharCode(lastChar);
				const isNextPunctChar = isMdAsciiPunct(nextChar) || isPunctCharCode(nextChar);
				const isLastWhiteSpace = isWhiteSpace$2(lastChar);
				const isNextWhiteSpace = isWhiteSpace$2(nextChar);
				if (isNextWhiteSpace) canOpen = false;
				else if (isNextPunctChar) {
					if (!(isLastWhiteSpace || isLastPunctChar)) canOpen = false;
				}
				if (isLastWhiteSpace) canClose = false;
				else if (isLastPunctChar) {
					if (!(isNextWhiteSpace || isNextPunctChar)) canClose = false;
				}
				if (nextChar === 34 && t[0] === "\"") {
					if (lastChar >= 48 && lastChar <= 57) canClose = canOpen = false;
				}
				if (canOpen && canClose) {
					canOpen = isLastPunctChar;
					canClose = isNextPunctChar;
				}
				if (!canOpen && !canClose) {
					if (isSingle) addReplacement(replacements, i, t.index, APOSTROPHE);
					continue;
				}
				if (canClose) {
					j = isSingle ? heads.single : heads.double;
					if (j >= 0 && stack[j].level === thisLevel) {
						const item = stack[j];
						let openQuote;
						let closeQuote;
						if (isSingle) {
							openQuote = state.md.options.quotes[2];
							closeQuote = state.md.options.quotes[3];
						} else {
							openQuote = state.md.options.quotes[0];
							closeQuote = state.md.options.quotes[1];
						}
						addReplacement(replacements, i, t.index, closeQuote);
						addReplacement(replacements, item.tokenIdx, item.contentPos, openQuote);
						truncateStack(stack, heads, j);
						continue OUTER;
					}
				}
				if (canOpen) {
					if (stack.length >= MAX_OPENERS) return;
					stack.push({
						tokenIdx: i,
						contentPos: t.index,
						isSingleQuote: isSingle,
						level: thisLevel,
						prevSameQuoteIdx: isSingle ? heads.single : heads.double
					});
					if (isSingle) heads.single = stack.length - 1;
					else heads.double = stack.length - 1;
				} else if (canClose && isSingle) addReplacement(replacements, i, t.index, APOSTROPHE);
			}
		}
		Object.keys(replacements).forEach(function(tokenIdx) {
			const idx = Number(tokenIdx);
			tokens[idx].content = applyReplacements(tokens[idx].content, replacements[tokenIdx]);
		});
	}
	function smartquotes(state) {
		if (!state.md.options.typographer) return;
		for (let blkIdx = state.tokens.length - 1; blkIdx >= 0; blkIdx--) {
			if (state.tokens[blkIdx].type !== "inline" || !QUOTE_TEST_RE.test(state.tokens[blkIdx].content)) continue;
			process_inlines(state.tokens[blkIdx].children, state);
		}
	}
	function join_alt(tokens) {
		let curr, last;
		const max = tokens.length;
		for (curr = 0; curr < max; curr++) if (tokens[curr].type === "text_special") tokens[curr].type = "text";
		for (curr = last = 0; curr < max; curr++) if (tokens[curr].type === "text" && curr + 1 < max && tokens[curr + 1].type === "text") tokens[curr + 1].content = tokens[curr].content + tokens[curr + 1].content;
		else {
			if (curr !== last) tokens[last] = tokens[curr];
			last++;
		}
		if (curr !== last) tokens.length = last;
	}
	function text_join(state) {
		let curr, last;
		const blockTokens = state.tokens;
		const l = blockTokens.length;
		for (let j = 0; j < l; j++) {
			if (blockTokens[j].type !== "inline") continue;
			const tokens = blockTokens[j].children;
			const max = tokens.length;
			for (curr = 0; curr < max; curr++) {
				if (tokens[curr].type === "text_special") tokens[curr].type = "text";
				if (tokens[curr].children) join_alt(tokens[curr].children);
			}
			for (curr = last = 0; curr < max; curr++) if (tokens[curr].type === "text" && curr + 1 < max && tokens[curr + 1].type === "text") tokens[curr + 1].content = tokens[curr].content + tokens[curr + 1].content;
			else {
				if (curr !== last) tokens[last] = tokens[curr];
				last++;
			}
			if (curr !== last) tokens.length = last;
		}
	}
	var _rules$2 = [
		["normalize", normalize$1],
		["block", block],
		["strip_references", strip_references],
		["inline", inline],
		["linkify", linkify$1],
		["replacements", replace$1],
		["smartquotes", smartquotes],
		["text_join", text_join]
	];
	/**
	* Top-level rules executor. Glues block/inline parsers and does intermediate
	* transformations.
	*/
	var ParserCore = class {
		constructor() {
			_defineProperty(
				this,
				/**
				* {@link Ruler} instance. Keep configuration of core rules.
				*/
				"ruler",
				new Ruler$1()
			);
			_defineProperty(this, "State", StateCore);
			for (let i = 0; i < _rules$2.length; i++) this.ruler.push(_rules$2[i][0], _rules$2[i][1]);
		}
		/**
		* Executes core chain rules.
		*/
		process(state) {
			const rules = this.ruler.getRules("");
			for (let i = 0, l = rules.length; i < l; i++) rules[i](state);
		}
	};
	/** Mutable state passed to block rules while tokenizing a source document. */
	var StateBlock = class {
		constructor(src, md, env, tokens) {
			_defineProperty(this, "bMarks", []);
			_defineProperty(this, "eMarks", []);
			_defineProperty(this, "tShift", []);
			_defineProperty(this, "sCount", []);
			_defineProperty(this, "bsCount", []);
			_defineProperty(this, "blkIndent", 0);
			_defineProperty(this, "line", 0);
			_defineProperty(this, "lineMax", 0);
			_defineProperty(this, "tight", false);
			_defineProperty(this, "listIndent", -1);
			_defineProperty(this, "parentType", "root");
			_defineProperty(this, "level", 0);
			_defineProperty(this, "Token", Token);
			this.src = src;
			this.md = md;
			this.env = env;
			this.tokens = tokens;
			const s = this.src;
			for (let start = 0, pos = 0, indent = 0, offset = 0, len = s.length, indent_found = false; pos < len; pos++) {
				const ch = s.charCodeAt(pos);
				if (!indent_found) {
					if (isSpace(ch)) {
						indent++;
						if (ch === 9) offset += 4 - offset % 4;
						else offset++;
						continue;
					} else indent_found = true;
				}
				if (ch === 10 || pos === len - 1) {
					if (ch !== 10) pos++;
					this.bMarks.push(start);
					this.eMarks.push(pos);
					this.tShift.push(indent);
					this.sCount.push(offset);
					this.bsCount.push(0);
					indent_found = false;
					indent = 0;
					offset = 0;
					start = pos + 1;
				}
			}
			this.bMarks.push(s.length);
			this.eMarks.push(s.length);
			this.tShift.push(0);
			this.sCount.push(0);
			this.bsCount.push(0);
			this.lineMax = this.bMarks.length - 1;
		}
		push(type, tag, nesting) {
			const token = new Token(type, tag, nesting);
			token.block = true;
			if (nesting < 0) this.level--;
			token.level = this.level;
			if (nesting > 0) this.level++;
			this.tokens.push(token);
			return token;
		}
		isEmpty(line) {
			return this.bMarks[line] + this.tShift[line] >= this.eMarks[line];
		}
		skipEmptyLines(from) {
			for (let max = this.lineMax; from < max; from++) if (this.bMarks[from] + this.tShift[from] < this.eMarks[from]) break;
			return from;
		}
		skipSpaces(pos) {
			for (let max = this.src.length; pos < max; pos++) if (!isSpace(this.src.charCodeAt(pos))) break;
			return pos;
		}
		skipSpacesBack(pos, min) {
			if (pos <= min) return pos;
			while (pos > min) if (!isSpace(this.src.charCodeAt(--pos))) return pos + 1;
			return pos;
		}
		skipChars(pos, code) {
			for (let max = this.src.length; pos < max; pos++) if (this.src.charCodeAt(pos) !== code) break;
			return pos;
		}
		skipCharsBack(pos, code, min) {
			if (pos <= min) return pos;
			while (pos > min) if (code !== this.src.charCodeAt(--pos)) return pos + 1;
			return pos;
		}
		getLines(begin, end, indent, keepLastLF) {
			if (begin >= end) return "";
			const queue = new Array(end - begin);
			for (let i = 0, line = begin; line < end; line++, i++) {
				let lineIndent = 0;
				const lineStart = this.bMarks[line];
				let first = lineStart;
				let last;
				if (line + 1 < end || keepLastLF) last = this.eMarks[line] + 1;
				else last = this.eMarks[line];
				while (first < last && lineIndent < indent) {
					const ch = this.src.charCodeAt(first);
					if (isSpace(ch)) {
						if (ch === 9) lineIndent += 4 - (lineIndent + this.bsCount[line]) % 4;
						else lineIndent++;
					} else if (first - lineStart < this.tShift[line]) lineIndent++;
					else break;
					first++;
				}
				if (lineIndent > indent) queue[i] = new Array(lineIndent - indent + 1).join(" ") + this.src.slice(first, last);
				else queue[i] = this.src.slice(first, last);
			}
			return queue.join("");
		}
	};
	var MAX_AUTOCOMPLETED_CELLS = 65536;
	function getLine(state, line) {
		const pos = state.bMarks[line] + state.tShift[line];
		const max = state.eMarks[line];
		return state.src.slice(pos, max);
	}
	function escapedSplit(str) {
		const result = [];
		const max = str.length;
		let pos = 0;
		let ch = str.charCodeAt(pos);
		let isEscaped = false;
		let lastPos = 0;
		let current = "";
		while (pos < max) {
			if (ch === 124) {
				if (!isEscaped) {
					result.push(current + str.substring(lastPos, pos));
					current = "";
					lastPos = pos + 1;
				} else {
					current += str.substring(lastPos, pos - 1);
					lastPos = pos;
				}
			}
			isEscaped = ch === 92;
			pos++;
			ch = str.charCodeAt(pos);
		}
		result.push(current + str.substring(lastPos));
		return result;
	}
	function table(state, startLine, endLine, silent) {
		if (startLine + 2 > endLine) return false;
		let nextLine = startLine + 1;
		if (state.sCount[nextLine] < state.blkIndent) return false;
		if (state.sCount[nextLine] - state.blkIndent >= 4) return false;
		let pos = state.bMarks[nextLine] + state.tShift[nextLine];
		if (pos >= state.eMarks[nextLine]) return false;
		const firstCh = state.src.charCodeAt(pos++);
		if (firstCh !== 124 && firstCh !== 45 && firstCh !== 58) return false;
		if (pos >= state.eMarks[nextLine]) return false;
		const secondCh = state.src.charCodeAt(pos++);
		if (secondCh !== 124 && secondCh !== 45 && secondCh !== 58 && !isSpace(secondCh)) return false;
		if (firstCh === 45 && isSpace(secondCh)) return false;
		while (pos < state.eMarks[nextLine]) {
			const ch = state.src.charCodeAt(pos);
			if (ch !== 124 && ch !== 45 && ch !== 58 && !isSpace(ch)) return false;
			pos++;
		}
		let lineText = getLine(state, startLine + 1);
		let columns = lineText.split("|");
		const aligns = [];
		for (let i = 0; i < columns.length; i++) {
			const t = columns[i].trim();
			if (!t) {
				if (i === 0 || i === columns.length - 1) continue;
				else return false;
			}
			if (!/^:?-+:?$/.test(t)) return false;
			if (t.charCodeAt(t.length - 1) === 58) aligns.push(t.charCodeAt(0) === 58 ? "center" : "right");
			else if (t.charCodeAt(0) === 58) aligns.push("left");
			else aligns.push("");
		}
		lineText = getLine(state, startLine).trim();
		if (lineText.indexOf("|") === -1) return false;
		if (state.sCount[startLine] - state.blkIndent >= 4) return false;
		columns = escapedSplit(lineText);
		if (columns.length && columns[0] === "") columns.shift();
		if (columns.length && columns[columns.length - 1] === "") columns.pop();
		const columnCount = columns.length;
		if (columnCount === 0 || columnCount !== aligns.length) return false;
		if (silent) return true;
		const oldParentType = state.parentType;
		state.parentType = "table";
		const terminatorRules = state.md.block.ruler.getRules("blockquote");
		const token_to = state.push("table_open", "table", 1);
		const tableLines = [startLine, 0];
		token_to.map = tableLines;
		const token_tho = state.push("thead_open", "thead", 1);
		token_tho.map = [startLine, startLine + 1];
		const token_htro = state.push("tr_open", "tr", 1);
		token_htro.map = [startLine, startLine + 1];
		for (let i = 0; i < columns.length; i++) {
			const token_ho = state.push("th_open", "th", 1);
			if (aligns[i]) token_ho.attrs = [["style", `text-align:${aligns[i]}`]];
			const token_il = state.push("inline", "", 0);
			token_il.content = columns[i].trim();
			token_il.children = [];
			state.push("th_close", "th", -1);
		}
		state.push("tr_close", "tr", -1);
		state.push("thead_close", "thead", -1);
		let tbodyLines;
		let autocompletedCells = 0;
		for (nextLine = startLine + 2; nextLine < endLine; nextLine++) {
			if (state.sCount[nextLine] < state.blkIndent) break;
			let terminate = false;
			for (let i = 0, l = terminatorRules.length; i < l; i++) if (terminatorRules[i](state, nextLine, endLine, true)) {
				terminate = true;
				break;
			}
			if (terminate) break;
			lineText = getLine(state, nextLine).trim();
			if (!lineText) break;
			if (state.sCount[nextLine] - state.blkIndent >= 4) break;
			columns = escapedSplit(lineText);
			if (columns.length && columns[0] === "") columns.shift();
			if (columns.length && columns[columns.length - 1] === "") columns.pop();
			autocompletedCells += columnCount - columns.length;
			if (autocompletedCells > MAX_AUTOCOMPLETED_CELLS) break;
			if (nextLine === startLine + 2) {
				const token_tbo = state.push("tbody_open", "tbody", 1);
				token_tbo.map = tbodyLines = [startLine + 2, 0];
			}
			const token_tro = state.push("tr_open", "tr", 1);
			token_tro.map = [nextLine, nextLine + 1];
			for (let i = 0; i < columnCount; i++) {
				const token_tdo = state.push("td_open", "td", 1);
				if (aligns[i]) token_tdo.attrs = [["style", `text-align:${aligns[i]}`]];
				const token_il = state.push("inline", "", 0);
				token_il.content = columns[i] ? columns[i].trim() : "";
				token_il.children = [];
				state.push("td_close", "td", -1);
			}
			state.push("tr_close", "tr", -1);
		}
		if (tbodyLines) {
			state.push("tbody_close", "tbody", -1);
			tbodyLines[1] = nextLine;
		}
		state.push("table_close", "table", -1);
		tableLines[1] = nextLine;
		state.parentType = oldParentType;
		state.line = nextLine;
		return true;
	}
	function code(state, startLine, endLine) {
		if (state.sCount[startLine] - state.blkIndent < 4) return false;
		let nextLine = startLine + 1;
		let last = nextLine;
		while (nextLine < endLine) {
			if (state.isEmpty(nextLine)) {
				nextLine++;
				continue;
			}
			if (state.sCount[nextLine] - state.blkIndent >= 4) {
				nextLine++;
				last = nextLine;
				continue;
			}
			break;
		}
		state.line = last;
		const token = state.push("code_block", "code", 0);
		token.content = state.getLines(startLine, last, 4 + state.blkIndent, false) + "\n";
		token.map = [startLine, state.line];
		return true;
	}
	function fence(state, startLine, endLine, silent) {
		let pos = state.bMarks[startLine] + state.tShift[startLine];
		let max = state.eMarks[startLine];
		if (state.sCount[startLine] - state.blkIndent >= 4) return false;
		if (pos + 3 > max) return false;
		const marker = state.src.charCodeAt(pos);
		if (marker !== 126 && marker !== 96) return false;
		let mem = pos;
		pos = state.skipChars(pos, marker);
		let len = pos - mem;
		if (len < 3) return false;
		const markup = state.src.slice(mem, pos);
		const params = state.src.slice(pos, max);
		if (marker === 96) {
			if (params.indexOf(String.fromCharCode(marker)) >= 0) return false;
		}
		if (silent) return true;
		let nextLine = startLine;
		let haveEndMarker = false;
		for (;;) {
			nextLine++;
			if (nextLine >= endLine) break;
			pos = mem = state.bMarks[nextLine] + state.tShift[nextLine];
			max = state.eMarks[nextLine];
			if (pos < max && state.sCount[nextLine] < state.blkIndent) break;
			if (state.src.charCodeAt(pos) !== marker) continue;
			if (state.sCount[nextLine] - state.blkIndent >= 4) continue;
			pos = state.skipChars(pos, marker);
			if (pos - mem < len) continue;
			pos = state.skipSpaces(pos);
			if (pos < max) continue;
			haveEndMarker = true;
			break;
		}
		len = state.sCount[startLine];
		state.line = nextLine + (haveEndMarker ? 1 : 0);
		const token = state.push("fence", "code", 0);
		token.info = params;
		token.content = state.getLines(startLine + 1, nextLine, len, true);
		token.markup = markup;
		token.map = [startLine, state.line];
		return true;
	}
	function blockquote(state, startLine, endLine, silent) {
		let pos = state.bMarks[startLine] + state.tShift[startLine];
		let max = state.eMarks[startLine];
		const oldLineMax = state.lineMax;
		if (state.sCount[startLine] - state.blkIndent >= 4) return false;
		if (state.src.charCodeAt(pos) !== 62) return false;
		if (silent) return true;
		const oldBMarks = [];
		const oldBSCount = [];
		const oldSCount = [];
		const oldTShift = [];
		const terminatorRules = state.md.block.ruler.getRules("blockquote");
		const oldParentType = state.parentType;
		state.parentType = "blockquote";
		let lastLineEmpty = false;
		let nextLine;
		for (nextLine = startLine; nextLine < endLine; nextLine++) {
			const isOutdented = state.sCount[nextLine] < state.blkIndent;
			pos = state.bMarks[nextLine] + state.tShift[nextLine];
			max = state.eMarks[nextLine];
			if (pos >= max) break;
			if (state.src.charCodeAt(pos++) === 62 && !isOutdented) {
				let initial = state.sCount[nextLine] + 1;
				let spaceAfterMarker;
				let adjustTab;
				if (state.src.charCodeAt(pos) === 32) {
					pos++;
					initial++;
					adjustTab = false;
					spaceAfterMarker = true;
				} else if (state.src.charCodeAt(pos) === 9) {
					spaceAfterMarker = true;
					if ((state.bsCount[nextLine] + initial) % 4 === 3) {
						pos++;
						initial++;
						adjustTab = false;
					} else adjustTab = true;
				} else spaceAfterMarker = false;
				let offset = initial;
				oldBMarks.push(state.bMarks[nextLine]);
				state.bMarks[nextLine] = pos;
				while (pos < max) {
					const ch = state.src.charCodeAt(pos);
					if (isSpace(ch)) {
						if (ch === 9) offset += 4 - (offset + state.bsCount[nextLine] + (adjustTab ? 1 : 0)) % 4;
						else offset++;
					} else break;
					pos++;
				}
				lastLineEmpty = pos >= max;
				oldBSCount.push(state.bsCount[nextLine]);
				state.bsCount[nextLine] = state.sCount[nextLine] + 1 + (spaceAfterMarker ? 1 : 0);
				oldSCount.push(state.sCount[nextLine]);
				state.sCount[nextLine] = offset - initial;
				oldTShift.push(state.tShift[nextLine]);
				state.tShift[nextLine] = pos - state.bMarks[nextLine];
				continue;
			}
			if (lastLineEmpty) break;
			let terminate = false;
			for (let i = 0, l = terminatorRules.length; i < l; i++) if (terminatorRules[i](state, nextLine, endLine, true)) {
				terminate = true;
				break;
			}
			if (terminate) {
				state.lineMax = nextLine;
				if (state.blkIndent !== 0) {
					oldBMarks.push(state.bMarks[nextLine]);
					oldBSCount.push(state.bsCount[nextLine]);
					oldTShift.push(state.tShift[nextLine]);
					oldSCount.push(state.sCount[nextLine]);
					state.sCount[nextLine] -= state.blkIndent;
				}
				break;
			}
			oldBMarks.push(state.bMarks[nextLine]);
			oldBSCount.push(state.bsCount[nextLine]);
			oldTShift.push(state.tShift[nextLine]);
			oldSCount.push(state.sCount[nextLine]);
			state.sCount[nextLine] = -1;
		}
		const oldIndent = state.blkIndent;
		state.blkIndent = 0;
		const token_o = state.push("blockquote_open", "blockquote", 1);
		token_o.markup = ">";
		const lines = [startLine, 0];
		token_o.map = lines;
		state.md.block.tokenize(state, startLine, nextLine);
		const token_c = state.push("blockquote_close", "blockquote", -1);
		token_c.markup = ">";
		state.lineMax = oldLineMax;
		state.parentType = oldParentType;
		lines[1] = state.line;
		for (let i = 0; i < oldTShift.length; i++) {
			state.bMarks[i + startLine] = oldBMarks[i];
			state.tShift[i + startLine] = oldTShift[i];
			state.sCount[i + startLine] = oldSCount[i];
			state.bsCount[i + startLine] = oldBSCount[i];
		}
		state.blkIndent = oldIndent;
		return true;
	}
	function hr(state, startLine, endLine, silent) {
		const max = state.eMarks[startLine];
		if (state.sCount[startLine] - state.blkIndent >= 4) return false;
		let pos = state.bMarks[startLine] + state.tShift[startLine];
		const marker = state.src.charCodeAt(pos++);
		if (marker !== 42 && marker !== 45 && marker !== 95) return false;
		let cnt = 1;
		while (pos < max) {
			const ch = state.src.charCodeAt(pos++);
			if (ch !== marker && !isSpace(ch)) return false;
			if (ch === marker) cnt++;
		}
		if (cnt < 3) return false;
		if (silent) return true;
		state.line = startLine + 1;
		const token = state.push("hr", "hr", 0);
		token.map = [startLine, state.line];
		token.markup = Array(cnt + 1).join(String.fromCharCode(marker));
		return true;
	}
	function skipBulletListMarker(state, startLine) {
		const max = state.eMarks[startLine];
		let pos = state.bMarks[startLine] + state.tShift[startLine];
		const marker = state.src.charCodeAt(pos++);
		if (marker !== 42 && marker !== 45 && marker !== 43) return -1;
		if (pos < max) {
			if (!isSpace(state.src.charCodeAt(pos))) return -1;
		}
		return pos;
	}
	function skipOrderedListMarker(state, startLine) {
		const start = state.bMarks[startLine] + state.tShift[startLine];
		const max = state.eMarks[startLine];
		let pos = start;
		if (pos + 1 >= max) return -1;
		let ch = state.src.charCodeAt(pos++);
		if (ch < 48 || ch > 57) return -1;
		for (;;) {
			if (pos >= max) return -1;
			ch = state.src.charCodeAt(pos++);
			if (ch >= 48 && ch <= 57) {
				if (pos - start >= 10) return -1;
				continue;
			}
			if (ch === 41 || ch === 46) break;
			return -1;
		}
		if (pos < max) {
			ch = state.src.charCodeAt(pos);
			if (!isSpace(ch)) return -1;
		}
		return pos;
	}
	function markTightParagraphs(state, idx) {
		const level = state.level + 2;
		for (let i = idx + 2, l = state.tokens.length - 2; i < l; i++) if (state.tokens[i].level === level && state.tokens[i].type === "paragraph_open") {
			state.tokens[i + 2].hidden = true;
			state.tokens[i].hidden = true;
			i += 2;
		}
	}
	function list(state, startLine, endLine, silent) {
		let max, pos, start, token;
		let nextLine = startLine;
		let tight = true;
		if (state.sCount[nextLine] - state.blkIndent >= 4) return false;
		if (state.listIndent >= 0 && state.sCount[nextLine] - state.listIndent >= 4 && state.sCount[nextLine] < state.blkIndent) return false;
		let isTerminatingParagraph = false;
		if (silent && state.parentType === "paragraph") {
			if (state.sCount[nextLine] >= state.blkIndent) isTerminatingParagraph = true;
		}
		let isOrdered;
		let markerValue;
		let posAfterMarker;
		if ((posAfterMarker = skipOrderedListMarker(state, nextLine)) >= 0) {
			isOrdered = true;
			start = state.bMarks[nextLine] + state.tShift[nextLine];
			markerValue = Number(state.src.slice(start, posAfterMarker - 1));
			if (isTerminatingParagraph && markerValue !== 1) return false;
		} else if ((posAfterMarker = skipBulletListMarker(state, nextLine)) >= 0) isOrdered = false;
		else return false;
		if (isTerminatingParagraph) {
			if (state.skipSpaces(posAfterMarker) >= state.eMarks[nextLine]) return false;
		}
		if (silent) return true;
		const markerCharCode = state.src.charCodeAt(posAfterMarker - 1);
		const listTokIdx = state.tokens.length;
		if (isOrdered) {
			token = state.push("ordered_list_open", "ol", 1);
			if (markerValue !== 1) token.attrs = [["start", markerValue]];
		} else token = state.push("bullet_list_open", "ul", 1);
		const listLines = [nextLine, 0];
		token.map = listLines;
		token.markup = String.fromCharCode(markerCharCode);
		let prevEmptyEnd = false;
		const terminatorRules = state.md.block.ruler.getRules("list");
		const oldParentType = state.parentType;
		state.parentType = "list";
		while (nextLine < endLine) {
			pos = posAfterMarker;
			max = state.eMarks[nextLine];
			const initial = state.sCount[nextLine] + posAfterMarker - (state.bMarks[nextLine] + state.tShift[nextLine]);
			let offset = initial;
			while (pos < max) {
				const ch = state.src.charCodeAt(pos);
				if (ch === 9) offset += 4 - (offset + state.bsCount[nextLine]) % 4;
				else if (ch === 32) offset++;
				else break;
				pos++;
			}
			const contentStart = pos;
			let indentAfterMarker;
			if (contentStart >= max) indentAfterMarker = 1;
			else indentAfterMarker = offset - initial;
			if (indentAfterMarker > 4) indentAfterMarker = 1;
			const indent = initial + indentAfterMarker;
			token = state.push("list_item_open", "li", 1);
			token.markup = String.fromCharCode(markerCharCode);
			const itemLines = [nextLine, 0];
			token.map = itemLines;
			if (isOrdered) token.info = state.src.slice(start, posAfterMarker - 1);
			const oldTight = state.tight;
			const oldTShift = state.tShift[nextLine];
			const oldSCount = state.sCount[nextLine];
			const oldListIndent = state.listIndent;
			state.listIndent = state.blkIndent;
			state.blkIndent = indent;
			state.tight = true;
			state.tShift[nextLine] = contentStart - state.bMarks[nextLine];
			state.sCount[nextLine] = offset;
			if (contentStart >= max && state.isEmpty(nextLine + 1)) state.line = Math.min(state.line + 2, endLine);
			else state.md.block.tokenize(state, nextLine, endLine);
			if (!state.tight || prevEmptyEnd) tight = false;
			prevEmptyEnd = state.line - nextLine > 1 && state.isEmpty(state.line - 1);
			state.blkIndent = state.listIndent;
			state.listIndent = oldListIndent;
			state.tShift[nextLine] = oldTShift;
			state.sCount[nextLine] = oldSCount;
			state.tight = oldTight;
			token = state.push("list_item_close", "li", -1);
			token.markup = String.fromCharCode(markerCharCode);
			nextLine = state.line;
			itemLines[1] = nextLine;
			if (nextLine >= endLine) break;
			if (state.sCount[nextLine] < state.blkIndent) break;
			if (state.sCount[nextLine] - state.blkIndent >= 4) break;
			let terminate = false;
			for (let i = 0, l = terminatorRules.length; i < l; i++) if (terminatorRules[i](state, nextLine, endLine, true)) {
				terminate = true;
				break;
			}
			if (terminate) break;
			if (isOrdered) {
				posAfterMarker = skipOrderedListMarker(state, nextLine);
				if (posAfterMarker < 0) break;
				start = state.bMarks[nextLine] + state.tShift[nextLine];
			} else {
				posAfterMarker = skipBulletListMarker(state, nextLine);
				if (posAfterMarker < 0) break;
			}
			if (markerCharCode !== state.src.charCodeAt(posAfterMarker - 1)) break;
		}
		if (isOrdered) token = state.push("ordered_list_close", "ol", -1);
		else token = state.push("bullet_list_close", "ul", -1);
		token.markup = String.fromCharCode(markerCharCode);
		listLines[1] = nextLine;
		state.line = nextLine;
		state.parentType = oldParentType;
		if (tight) markTightParagraphs(state, listTokIdx);
		return true;
	}
	var MAX_LABEL_LENGTH = 999;
	function countCodePoints(str) {
		let length = str.length;
		for (let i = 0; i < str.length - 1; i++) {
			const high = str.charCodeAt(i);
			if (high < 55296 || high > 56319) continue;
			const low = str.charCodeAt(i + 1);
			if (low >= 56320 && low <= 57343) {
				length--;
				i++;
			}
		}
		return length;
	}
	function lineEnd(state, line) {
		return Math.min(state.eMarks[line] + 1, state.src.length);
	}
	function getNextLinePos(state, nextLine) {
		const endLine = state.lineMax;
		if (nextLine >= endLine || state.isEmpty(nextLine)) return -1;
		let isContinuation = false;
		if (state.sCount[nextLine] - state.blkIndent > 3) isContinuation = true;
		if (state.sCount[nextLine] < 0) isContinuation = true;
		if (!isContinuation) {
			const terminatorRules = state.md.block.ruler.getRules("reference");
			const oldParentType = state.parentType;
			state.parentType = "reference";
			let terminate = false;
			for (let i = 0, l = terminatorRules.length; i < l; i++) if (terminatorRules[i](state, nextLine, endLine, true)) {
				terminate = true;
				break;
			}
			state.parentType = oldParentType;
			if (terminate) return -1;
		}
		return state.bMarks[nextLine] + state.tShift[nextLine];
	}
	function reference(state, startLine, _endLine, silent) {
		const src = state.src;
		let pos = state.bMarks[startLine] + state.tShift[startLine];
		let nextLine = startLine + 1;
		if (state.sCount[startLine] - state.blkIndent >= 4) return false;
		if (src.charCodeAt(pos) !== 91) return false;
		let max = lineEnd(state, startLine);
		let rawLabel = "";
		let labelEnd = -1;
		let segmentStart = ++pos;
		while (pos < max) {
			if (rawLabel.length + pos - segmentStart > MAX_LABEL_LENGTH * 2) return false;
			let ch = src.charCodeAt(pos);
			if (ch === 91) return false;
			if (ch === 93) {
				labelEnd = pos;
				break;
			}
			if (ch === 92) ch = src.charCodeAt(++pos);
			if (ch === 10 && pos < max) {
				const nextPos = getNextLinePos(state, nextLine);
				if (nextPos < 0) return false;
				rawLabel += src.slice(segmentStart, max);
				pos = segmentStart = nextPos;
				max = lineEnd(state, nextLine++);
				continue;
			}
			pos++;
		}
		if (labelEnd < 0 || src.charCodeAt(labelEnd + 1) !== 58) return false;
		rawLabel += src.slice(segmentStart, labelEnd);
		if (rawLabel.length > MAX_LABEL_LENGTH && countCodePoints(rawLabel) > MAX_LABEL_LENGTH) return false;
		pos = labelEnd + 2;
		while (pos < max) {
			const ch = src.charCodeAt(pos);
			if (ch === 10) {
				const nextPos = getNextLinePos(state, nextLine);
				if (nextPos < 0) break;
				pos = nextPos;
				max = lineEnd(state, nextLine++);
			} else if (isSpace(ch)) pos++;
			else break;
		}
		const destRes = state.md.helpers.parseLinkDestination(src, pos, max);
		if (!destRes.ok) return false;
		const href = state.md.normalizeLink(destRes.str);
		if (!state.md.validateLink(href)) return false;
		pos = destRes.pos;
		const destEndPos = pos;
		const destEndMax = max;
		const destEndLineNo = nextLine;
		while (pos < max) {
			const ch = src.charCodeAt(pos);
			if (ch === 10) {
				const nextPos = getNextLinePos(state, nextLine);
				if (nextPos < 0) break;
				pos = nextPos;
				max = lineEnd(state, nextLine++);
			} else if (isSpace(ch)) pos++;
			else break;
		}
		const titleStart = pos;
		let titleRes = state.md.helpers.parseLinkTitle(src, pos, max);
		while (titleRes.can_continue) {
			const nextPos = getNextLinePos(state, nextLine);
			if (nextPos < 0) break;
			pos = nextPos;
			max = lineEnd(state, nextLine++);
			titleRes = state.md.helpers.parseLinkTitle(src, pos, max, titleRes);
		}
		let title;
		if (titleStart !== destEndPos && titleRes.ok) {
			title = titleRes.str;
			pos = titleRes.pos;
		} else {
			title = "";
			pos = destEndPos;
			max = destEndMax;
			nextLine = destEndLineNo;
		}
		while (pos < max) {
			if (!isSpace(src.charCodeAt(pos))) break;
			pos++;
		}
		if (pos < max && src.charCodeAt(pos) !== 10) {
			if (title) {
				title = "";
				pos = destEndPos;
				max = destEndMax;
				nextLine = destEndLineNo;
				while (pos < max) {
					if (!isSpace(src.charCodeAt(pos))) break;
					pos++;
				}
			}
		}
		if (pos < max && src.charCodeAt(pos) !== 10) return false;
		const label = normalizeReference(rawLabel);
		if (!label) return false;
		/* istanbul ignore if */
		if (silent) return true;
		if (typeof state.env.references === "undefined") state.env.references = {};
		if (typeof state.env.references[label] === "undefined") state.env.references[label] = {
			title,
			href
		};
		const token = state.push("reference_definition", "", 0);
		token.map = [startLine, nextLine];
		token.hidden = true;
		const meta = Object.create(null);
		meta.label = label;
		token.meta = meta;
		state.line = nextLine;
		return true;
	}
	var html_blocks_default = [
		"address",
		"article",
		"aside",
		"base",
		"basefont",
		"blockquote",
		"body",
		"caption",
		"center",
		"col",
		"colgroup",
		"dd",
		"details",
		"dialog",
		"dir",
		"div",
		"dl",
		"dt",
		"fieldset",
		"figcaption",
		"figure",
		"footer",
		"form",
		"frame",
		"frameset",
		"h1",
		"h2",
		"h3",
		"h4",
		"h5",
		"h6",
		"head",
		"header",
		"hr",
		"html",
		"iframe",
		"legend",
		"li",
		"link",
		"main",
		"menu",
		"menuitem",
		"nav",
		"noframes",
		"ol",
		"optgroup",
		"option",
		"p",
		"param",
		"search",
		"section",
		"summary",
		"table",
		"tbody",
		"td",
		"tfoot",
		"th",
		"thead",
		"title",
		"tr",
		"track",
		"ul"
	];
	var open_tag = `<[A-Za-z][A-Za-z0-9\\-]*(?:\\s+[a-zA-Z_:][a-zA-Z0-9:._-]*(?:\\s*=\\s*(?:[^"'=<>\`\\x00-\\x20]+|'[^']*'|"[^"]*"))?)*\\s*\\/?>`;
	var close_tag = "<\\/[A-Za-z][A-Za-z0-9\\-]*\\s*>";
	new RegExp(`^(?:${open_tag}|${close_tag}|<!---?>|<!--(?:[^-]|-[^-]|--[^>])*-->|<[?][\\s\\S]*?[?]>|<![A-Za-z][^>]*>|<!\\[CDATA\\[[\\s\\S]*?\\]\\]>)`);
	var HTML_OPEN_CLOSE_TAG_RE = new RegExp(`^(?:${open_tag}|${close_tag})`);
	var HTML_SEQUENCES = [
		[
			/^<(script|pre|style|textarea)(?=(\s|>|$))/i,
			/<\/(script|pre|style|textarea)>/i,
			true
		],
		[
			/^<!--/,
			/-->/,
			true
		],
		[
			/^<\?/,
			/\?>/,
			true
		],
		[
			/^<![A-Za-z]/,
			/>/,
			true
		],
		[
			/^<!\[CDATA\[/,
			/\]\]>/,
			true
		],
		[
			new RegExp(`^</?(${html_blocks_default.join("|")})(?=(\\s|/?>|$))`, "i"),
			/^$/,
			true
		],
		[
			new RegExp(`${HTML_OPEN_CLOSE_TAG_RE.source}\\s*$`),
			/^$/,
			false
		]
	];
	function html_block(state, startLine, endLine, silent) {
		let pos = state.bMarks[startLine] + state.tShift[startLine];
		let max = state.eMarks[startLine];
		if (state.sCount[startLine] - state.blkIndent >= 4) return false;
		if (!state.md.options.html) return false;
		if (state.src.charCodeAt(pos) !== 60) return false;
		let lineText = state.src.slice(pos, max);
		let i = 0;
		for (; i < HTML_SEQUENCES.length; i++) if (HTML_SEQUENCES[i][0].test(lineText)) break;
		if (i === HTML_SEQUENCES.length) return false;
		if (silent) return HTML_SEQUENCES[i][2];
		let nextLine = startLine + 1;
		const endsOnBlankLine = HTML_SEQUENCES[i][1].test("");
		if (!HTML_SEQUENCES[i][1].test(lineText)) for (; nextLine < endLine; nextLine++) {
			if (state.sCount[nextLine] < state.blkIndent) {
				if (endsOnBlankLine || !state.isEmpty(nextLine)) break;
			}
			pos = state.bMarks[nextLine] + state.tShift[nextLine];
			max = state.eMarks[nextLine];
			lineText = state.src.slice(pos, max);
			if (HTML_SEQUENCES[i][1].test(lineText)) {
				if (lineText.length !== 0) nextLine++;
				break;
			}
		}
		state.line = nextLine;
		const token = state.push("html_block", "", 0);
		token.map = [startLine, nextLine];
		token.content = state.getLines(startLine, nextLine, state.blkIndent, true);
		return true;
	}
	function heading(state, startLine, endLine, silent) {
		let pos = state.bMarks[startLine] + state.tShift[startLine];
		let max = state.eMarks[startLine];
		if (state.sCount[startLine] - state.blkIndent >= 4) return false;
		let ch = state.src.charCodeAt(pos);
		if (ch !== 35 || pos >= max) return false;
		let level = 1;
		ch = state.src.charCodeAt(++pos);
		while (ch === 35 && pos < max && level <= 6) {
			level++;
			ch = state.src.charCodeAt(++pos);
		}
		if (level > 6 || pos < max && !isSpace(ch)) return false;
		if (silent) return true;
		max = state.skipSpacesBack(max, pos);
		const tmp = state.skipCharsBack(max, 35, pos);
		if (tmp > pos && isSpace(state.src.charCodeAt(tmp - 1))) max = tmp;
		state.line = startLine + 1;
		const token_o = state.push("heading_open", `h${level}`, 1);
		token_o.markup = "########".slice(0, level);
		token_o.map = [startLine, state.line];
		const token_i = state.push("inline", "", 0);
		token_i.content = asciiTrim(state.src.slice(pos, max));
		token_i.map = [startLine, state.line];
		token_i.children = [];
		const token_c = state.push("heading_close", `h${level}`, -1);
		token_c.markup = "########".slice(0, level);
		return true;
	}
	function lheading(state, startLine, endLine) {
		const terminatorRules = state.md.block.ruler.getRules("paragraph");
		if (state.sCount[startLine] - state.blkIndent >= 4) return false;
		const oldParentType = state.parentType;
		state.parentType = "paragraph";
		let level = 0;
		let marker;
		let nextLine = startLine + 1;
		for (; nextLine < endLine && !state.isEmpty(nextLine); nextLine++) {
			if (state.sCount[nextLine] - state.blkIndent > 3) continue;
			if (state.sCount[nextLine] >= state.blkIndent) {
				let pos = state.bMarks[nextLine] + state.tShift[nextLine];
				const max = state.eMarks[nextLine];
				if (pos < max) {
					marker = state.src.charCodeAt(pos);
					if (marker === 45 || marker === 61) {
						pos = state.skipChars(pos, marker);
						pos = state.skipSpaces(pos);
						if (pos >= max) {
							level = marker === 61 ? 1 : 2;
							break;
						}
					}
				}
			}
			if (state.sCount[nextLine] < 0) continue;
			let terminate = false;
			for (let i = 0, l = terminatorRules.length; i < l; i++) if (terminatorRules[i](state, nextLine, endLine, true)) {
				terminate = true;
				break;
			}
			if (terminate) break;
		}
		if (!level) {
			state.parentType = oldParentType;
			return false;
		}
		const content = asciiTrim(state.getLines(startLine, nextLine, state.blkIndent, false));
		state.line = nextLine + 1;
		const token_o = state.push("heading_open", `h${level}`, 1);
		token_o.markup = String.fromCharCode(marker);
		token_o.map = [startLine, state.line];
		const token_i = state.push("inline", "", 0);
		token_i.content = content;
		token_i.map = [startLine, state.line - 1];
		token_i.children = [];
		const token_c = state.push("heading_close", `h${level}`, -1);
		token_c.markup = String.fromCharCode(marker);
		state.parentType = oldParentType;
		return true;
	}
	function paragraph$1(state, startLine, endLine) {
		const terminatorRules = state.md.block.ruler.getRules("paragraph");
		const oldParentType = state.parentType;
		let nextLine = startLine + 1;
		state.parentType = "paragraph";
		for (; nextLine < endLine && !state.isEmpty(nextLine); nextLine++) {
			if (state.sCount[nextLine] - state.blkIndent > 3) continue;
			if (state.sCount[nextLine] < 0) continue;
			let terminate = false;
			for (let i = 0, l = terminatorRules.length; i < l; i++) if (terminatorRules[i](state, nextLine, endLine, true)) {
				terminate = true;
				break;
			}
			if (terminate) break;
		}
		const content = asciiTrim(state.getLines(startLine, nextLine, state.blkIndent, false));
		state.line = nextLine;
		const token_o = state.push("paragraph_open", "p", 1);
		token_o.map = [startLine, state.line];
		const token_i = state.push("inline", "", 0);
		token_i.content = content;
		token_i.map = [startLine, state.line];
		token_i.children = [];
		state.push("paragraph_close", "p", -1);
		state.parentType = oldParentType;
		return true;
	}
	var _rules$1 = [
		[
			"table",
			table,
			["paragraph", "reference"]
		],
		["code", code],
		[
			"fence",
			fence,
			[
				"paragraph",
				"reference",
				"blockquote",
				"list"
			]
		],
		[
			"blockquote",
			blockquote,
			[
				"paragraph",
				"reference",
				"blockquote",
				"list"
			]
		],
		[
			"hr",
			hr,
			[
				"paragraph",
				"reference",
				"blockquote",
				"list"
			]
		],
		[
			"list",
			list,
			[
				"paragraph",
				"reference",
				"blockquote"
			]
		],
		["reference", reference],
		[
			"html_block",
			html_block,
			[
				"paragraph",
				"reference",
				"blockquote"
			]
		],
		[
			"heading",
			heading,
			[
				"paragraph",
				"reference",
				"blockquote"
			]
		],
		["lheading", lheading],
		["paragraph", paragraph$1]
	];
	/**
	* Block-level tokenizer.
	*/
	var ParserBlock = class {
		constructor() {
			_defineProperty(
				this,
				/**
				* {@link Ruler} instance. Keep configuration of block rules.
				*/
				"ruler",
				new Ruler$1()
			);
			_defineProperty(this, "State", StateBlock);
			for (let i = 0; i < _rules$1.length; i++) this.ruler.push(_rules$1[i][0], _rules$1[i][1], { alt: (_rules$1[i][2] || []).slice() });
		}
		tokenize(state, startLine, endLine) {
			const rules = this.ruler.getRules("");
			const len = rules.length;
			const maxNesting = state.md.options.maxNesting;
			let line = startLine;
			let hasEmptyLines = false;
			while (line < endLine) {
				state.line = line = state.skipEmptyLines(line);
				if (line >= endLine) break;
				if (state.sCount[line] < state.blkIndent) break;
				if (state.level >= maxNesting) {
					state.line = endLine;
					break;
				}
				const prevLine = state.line;
				let ok = false;
				for (let i = 0; i < len; i++) {
					ok = rules[i](state, line, endLine, false);
					if (ok) {
						if (prevLine >= state.line) throw new Error("block rule didn't increment state.line");
						break;
					}
				}
				if (!ok) throw new Error("none of the block rules matched");
				state.tight = !hasEmptyLines;
				if (state.isEmpty(state.line - 1)) hasEmptyLines = true;
				line = state.line;
				if (line < endLine && state.isEmpty(line)) {
					hasEmptyLines = true;
					line++;
					state.line = line;
				}
			}
		}
		/**
		* Process input string and push block tokens into `outTokens`
		*/
		parse(src, md, env, outTokens) {
			if (!src) return;
			const state = new this.State(src, md, env, outTokens);
			this.tokenize(state, state.line, state.lineMax);
		}
	};
	/** Mutable state passed to inline rules while tokenizing inline content. */
	var StateInline = class {
		constructor(src, md, env, outTokens) {
			_defineProperty(this, "pos", 0);
			_defineProperty(this, "level", 0);
			_defineProperty(this, "pending", "");
			_defineProperty(this, "pendingLevel", 0);
			_defineProperty(this, "cache", {});
			_defineProperty(this, "backticks", {});
			_defineProperty(this, "backticksScanned", false);
			_defineProperty(this, "skipHtmlSpecial", false);
			_defineProperty(this, "linkLevel", 0);
			_defineProperty(this, "delimiters", []);
			_defineProperty(this, "_prev_delimiters", []);
			_defineProperty(this, "Token", Token);
			this.src = src;
			this.env = env;
			this.md = md;
			this.tokens = outTokens;
			this.tokens_meta = Array(outTokens.length);
			this.posMax = this.src.length;
		}
		pushPending() {
			const token = new Token("text", "", 0);
			token.content = this.pending;
			token.level = this.pendingLevel;
			this.tokens.push(token);
			this.pending = "";
			return token;
		}
		push(type, tag, nesting) {
			if (this.pending) this.pushPending();
			const token = new Token(type, tag, nesting);
			let token_meta = void 0;
			if (nesting < 0) {
				this.level--;
				this.delimiters = this._prev_delimiters.pop();
			}
			token.level = this.level;
			if (nesting > 0) {
				this.level++;
				this._prev_delimiters.push(this.delimiters);
				this.delimiters = [];
				token_meta = { delimiters: this.delimiters };
			}
			this.pendingLevel = this.level;
			this.tokens.push(token);
			this.tokens_meta.push(token_meta);
			return token;
		}
		scanDelims(start, canSplitWord) {
			const max = this.posMax;
			const marker = this.src.charCodeAt(start);
			let lastChar;
			if (start === 0) lastChar = 32;
			else if (start === 1) {
				lastChar = this.src.charCodeAt(0);
				if ((lastChar & 63488) === 55296) lastChar = 65533;
			} else {
				lastChar = this.src.charCodeAt(start - 1);
				if ((lastChar & 64512) === 56320) {
					const highSurr = this.src.charCodeAt(start - 2);
					lastChar = (highSurr & 64512) === 55296 ? 65536 + (highSurr - 55296 << 10) + (lastChar - 56320) : 65533;
				} else if ((lastChar & 64512) === 55296) lastChar = 65533;
			}
			let pos = start;
			while (pos < max && this.src.charCodeAt(pos) === marker) pos++;
			const count = pos - start;
			let nextChar = pos < max ? this.src.charCodeAt(pos) : 32;
			if ((nextChar & 64512) === 55296) {
				const lowSurr = this.src.charCodeAt(pos + 1);
				nextChar = (lowSurr & 64512) === 56320 ? 65536 + (nextChar - 55296 << 10) + (lowSurr - 56320) : 65533;
			} else if ((nextChar & 64512) === 56320) nextChar = 65533;
			const isLastPunctChar = isMdAsciiPunct(lastChar) || isPunctCharCode(lastChar);
			const isNextPunctChar = isMdAsciiPunct(nextChar) || isPunctCharCode(nextChar);
			const isLastWhiteSpace = isWhiteSpace$2(lastChar);
			const isNextWhiteSpace = isWhiteSpace$2(nextChar);
			const left_flanking = !isNextWhiteSpace && (!isNextPunctChar || isLastWhiteSpace || isLastPunctChar);
			const right_flanking = !isLastWhiteSpace && (!isLastPunctChar || isNextWhiteSpace || isNextPunctChar);
			return {
				can_open: left_flanking && (canSplitWord || !right_flanking || isLastPunctChar),
				can_close: right_flanking && (canSplitWord || !left_flanking || isNextPunctChar),
				length: count
			};
		}
	};
	function isTerminatorChar(ch) {
		switch (ch) {
			case 10:
			case 33:
			case 35:
			case 36:
			case 37:
			case 38:
			case 42:
			case 43:
			case 45:
			case 58:
			case 60:
			case 61:
			case 62:
			case 64:
			case 91:
			case 92:
			case 93:
			case 94:
			case 95:
			case 96:
			case 123:
			case 125:
			case 126: return true;
			default: return false;
		}
	}
	function text(state, silent) {
		let pos = state.pos;
		while (pos < state.posMax && !isTerminatorChar(state.src.charCodeAt(pos))) pos++;
		if (pos === state.pos) return false;
		if (!silent) state.pending += state.src.slice(state.pos, pos);
		state.pos = pos;
		return true;
	}
	function isAsciiAlpha(code) {
		return code >= 65 && code <= 90 || code >= 97 && code <= 122;
	}
	function isSchemeChar(code) {
		return code >= 65 && code <= 90 || code >= 97 && code <= 122 || code >= 48 && code <= 57 || code === 43 || code === 45 || code === 46;
	}
	function linkify(state, silent) {
		if (!state.md.options.linkify) return false;
		if (state.linkLevel > 0) return false;
		const pos = state.pos;
		const max = state.posMax;
		if (pos + 3 > max) return false;
		if (state.src.charCodeAt(pos) !== 58) return false;
		if (state.src.charCodeAt(pos + 1) !== 47) return false;
		if (state.src.charCodeAt(pos + 2) !== 47) return false;
		const protoMin = pos - Math.min(10, state.pending.length, pos);
		let protoStart = pos;
		while (protoStart > protoMin && isSchemeChar(state.src.charCodeAt(protoStart - 1))) protoStart--;
		if (protoStart === pos || !isAsciiAlpha(state.src.charCodeAt(protoStart))) return false;
		const protoLength = pos - protoStart;
		const link = state.md.linkify.matchAtStart(state.src.slice(protoStart));
		if (!link) return false;
		let url = link.url;
		if (url.length <= protoLength) return false;
		let urlEnd = url.length;
		while (urlEnd > 0 && url.charCodeAt(urlEnd - 1) === 42) urlEnd--;
		if (urlEnd !== url.length) url = url.slice(0, urlEnd);
		const fullUrl = state.md.normalizeLink(url);
		if (!state.md.validateLink(fullUrl)) return false;
		if (!silent) {
			state.pending = state.pending.slice(0, -protoLength);
			const token_o = state.push("link_open", "a", 1);
			token_o.attrs = [["href", fullUrl]];
			token_o.markup = "linkify";
			token_o.info = "auto";
			const token_t = state.push("text", "", 0);
			token_t.content = state.md.normalizeLinkText(url);
			const token_c = state.push("link_close", "a", -1);
			token_c.markup = "linkify";
			token_c.info = "auto";
		}
		state.pos += url.length - protoLength;
		return true;
	}
	function newline$1(state, silent) {
		let pos = state.pos;
		if (state.src.charCodeAt(pos) !== 10) return false;
		const pmax = state.pending.length - 1;
		const max = state.posMax;
		if (!silent) {
			if (pmax >= 0 && state.pending.charCodeAt(pmax) === 32) {
				if (pmax >= 1 && state.pending.charCodeAt(pmax - 1) === 32) {
					let ws = pmax - 1;
					while (ws >= 1 && state.pending.charCodeAt(ws - 1) === 32) ws--;
					state.pending = state.pending.slice(0, ws);
					state.push("hardbreak", "br", 0);
				} else {
					state.pending = state.pending.slice(0, -1);
					state.push("softbreak", "br", 0);
				}
			} else state.push("softbreak", "br", 0);
		}
		pos++;
		while (pos < max && isSpace(state.src.charCodeAt(pos))) pos++;
		state.pos = pos;
		return true;
	}
	var ESCAPED = [];
	for (let i = 0; i < 256; i++) ESCAPED.push(0);
	"\\!\"#$%&'()*+,./:;<=>?@[]^_`{|}~-".split("").forEach(function(ch) {
		ESCAPED[ch.charCodeAt(0)] = 1;
	});
	function escape(state, silent) {
		let pos = state.pos;
		const max = state.posMax;
		if (state.src.charCodeAt(pos) !== 92) return false;
		pos++;
		if (pos >= max) return false;
		let ch1 = state.src.charCodeAt(pos);
		if (ch1 === 10) {
			if (!silent) state.push("hardbreak", "br", 0);
			pos++;
			while (pos < max) {
				ch1 = state.src.charCodeAt(pos);
				if (!isSpace(ch1)) break;
				pos++;
			}
			state.pos = pos;
			return true;
		}
		if (ch1 === 32) {
			if (!silent) {
				const token = state.push("text_special", "", 0);
				token.content = "\\";
				token.markup = "\\";
				token.info = "escape";
			}
			state.pos = pos;
			return true;
		}
		let escapedStr = state.src[pos];
		if (ch1 >= 55296 && ch1 <= 56319 && pos + 1 < max) {
			const ch2 = state.src.charCodeAt(pos + 1);
			if (ch2 >= 56320 && ch2 <= 57343) {
				escapedStr += state.src[pos + 1];
				pos++;
			}
		}
		const origStr = "\\" + escapedStr;
		if (!silent) {
			const token = state.push("text_special", "", 0);
			if (ch1 < 256 && ESCAPED[ch1] !== 0) token.content = escapedStr;
			else token.content = origStr;
			token.markup = origStr;
			token.info = "escape";
		}
		state.pos = pos + 1;
		return true;
	}
	function buildLastRuns(src) {
		const lastRuns = {};
		let pos = 0;
		while ((pos = src.indexOf("`", pos)) !== -1) {
			const start = pos;
			while (src.charCodeAt(++pos) === 96);
			lastRuns[pos - start] = start;
		}
		return lastRuns;
	}
	function backtick(state, silent) {
		var _state$backticks$open;
		const start = state.pos;
		if (state.src.charCodeAt(start) !== 96) return false;
		const max = state.posMax;
		let pos = start + 1;
		while (pos < max && state.src.charCodeAt(pos) === 96) pos++;
		const marker = state.src.slice(start, pos);
		const openerLength = marker.length;
		if (!state.backticksScanned) {
			state.backticks = buildLastRuns(state.src);
			state.backticksScanned = true;
		}
		if (((_state$backticks$open = state.backticks[openerLength]) !== null && _state$backticks$open !== void 0 ? _state$backticks$open : -1) >= pos) {
			let matchEnd = pos;
			let matchStart;
			while ((matchStart = state.src.indexOf("`", matchEnd)) !== -1 && matchStart < max) {
				matchEnd = matchStart + 1;
				while (state.src.charCodeAt(matchEnd) === 96) matchEnd++;
				if (matchEnd > max) break;
				if (matchEnd - matchStart === openerLength) {
					if (!silent) {
						const token = state.push("code_inline", "code", 0);
						token.markup = marker;
						let content = state.src.slice(pos, matchStart).replace(/\n/g, " ");
						if (content.startsWith(" ") && content.endsWith(" ") && /[^ ]/.test(content)) content = content.slice(1, -1);
						token.content = content;
					}
					state.pos = matchEnd;
					return true;
				}
			}
		}
		if (!silent) state.pending += marker;
		state.pos = pos;
		return true;
	}
	function strikethrough_tokenize(state, silent) {
		const start = state.pos;
		const marker = state.src.charCodeAt(start);
		if (silent) return false;
		if (marker !== 126) return false;
		const scanned = state.scanDelims(state.pos, true);
		let len = scanned.length;
		const ch = String.fromCharCode(marker);
		if (len < 2) return false;
		let token;
		if (len % 2) {
			token = state.push("text", "", 0);
			token.content = ch;
			len--;
		}
		for (let i = 0; i < len; i += 2) {
			token = state.push("text", "", 0);
			token.content = ch + ch;
			state.delimiters.push({
				marker,
				length: 0,
				token: state.tokens.length - 1,
				end: -1,
				open: scanned.can_open,
				close: scanned.can_close
			});
		}
		state.pos += scanned.length;
		return true;
	}
	function postProcess$1(state, delimiters) {
		let token;
		const loneMarkers = [];
		const max = delimiters.length;
		for (let i = 0; i < max; i++) {
			const startDelim = delimiters[i];
			if (startDelim.marker !== 126) continue;
			if (startDelim.end === -1) continue;
			const endDelim = delimiters[startDelim.end];
			token = state.tokens[startDelim.token];
			token.type = "s_open";
			token.tag = "s";
			token.nesting = 1;
			token.markup = "~~";
			token.content = "";
			token = state.tokens[endDelim.token];
			token.type = "s_close";
			token.tag = "s";
			token.nesting = -1;
			token.markup = "~~";
			token.content = "";
			if (state.tokens[endDelim.token - 1].type === "text" && state.tokens[endDelim.token - 1].content === "~") loneMarkers.push(endDelim.token - 1);
		}
		while (loneMarkers.length) {
			const i = loneMarkers.pop();
			let j = i + 1;
			while (j < state.tokens.length && state.tokens[j].type === "s_close") j++;
			j--;
			if (i !== j) {
				token = state.tokens[j];
				state.tokens[j] = state.tokens[i];
				state.tokens[i] = token;
			}
		}
	}
	function strikethrough_postProcess(state) {
		const tokens_meta = state.tokens_meta;
		const max = state.tokens_meta.length;
		postProcess$1(state, state.delimiters);
		for (let curr = 0; curr < max; curr++) {
			var _tokens_meta$curr;
			const delimiters = (_tokens_meta$curr = tokens_meta[curr]) === null || _tokens_meta$curr === void 0 ? void 0 : _tokens_meta$curr.delimiters;
			if (delimiters) postProcess$1(state, delimiters);
		}
	}
	var strikethrough_default = {
		tokenize: strikethrough_tokenize,
		postProcess: strikethrough_postProcess
	};
	function emphasis_tokenize(state, silent) {
		const start = state.pos;
		const marker = state.src.charCodeAt(start);
		if (silent) return false;
		if (marker !== 95 && marker !== 42) return false;
		const scanned = state.scanDelims(state.pos, marker === 42);
		for (let i = 0; i < scanned.length; i++) {
			const token = state.push("text", "", 0);
			token.content = String.fromCharCode(marker);
			state.delimiters.push({
				marker,
				length: scanned.length,
				token: state.tokens.length - 1,
				end: -1,
				open: scanned.can_open,
				close: scanned.can_close
			});
		}
		state.pos += scanned.length;
		return true;
	}
	function postProcess(state, delimiters) {
		const max = delimiters.length;
		for (let i = max - 1; i >= 0; i--) {
			const startDelim = delimiters[i];
			if (startDelim.marker !== 95 && startDelim.marker !== 42) continue;
			if (startDelim.end === -1) continue;
			const endDelim = delimiters[startDelim.end];
			const isStrong = i > 0 && delimiters[i - 1].end === startDelim.end + 1 && delimiters[i - 1].marker === startDelim.marker && delimiters[i - 1].token === startDelim.token - 1 && delimiters[startDelim.end + 1].token === endDelim.token + 1;
			const ch = String.fromCharCode(startDelim.marker);
			const token_o = state.tokens[startDelim.token];
			token_o.type = isStrong ? "strong_open" : "em_open";
			token_o.tag = isStrong ? "strong" : "em";
			token_o.nesting = 1;
			token_o.markup = isStrong ? ch + ch : ch;
			token_o.content = "";
			const token_c = state.tokens[endDelim.token];
			token_c.type = isStrong ? "strong_close" : "em_close";
			token_c.tag = isStrong ? "strong" : "em";
			token_c.nesting = -1;
			token_c.markup = isStrong ? ch + ch : ch;
			token_c.content = "";
			if (isStrong) {
				state.tokens[delimiters[i - 1].token].content = "";
				state.tokens[delimiters[startDelim.end + 1].token].content = "";
				i--;
			}
		}
	}
	function emphasis_post_process(state) {
		const tokens_meta = state.tokens_meta;
		const max = state.tokens_meta.length;
		postProcess(state, state.delimiters);
		for (let curr = 0; curr < max; curr++) {
			var _tokens_meta$curr;
			const delimiters = (_tokens_meta$curr = tokens_meta[curr]) === null || _tokens_meta$curr === void 0 ? void 0 : _tokens_meta$curr.delimiters;
			if (delimiters) postProcess(state, delimiters);
		}
	}
	var emphasis_default = {
		tokenize: emphasis_tokenize,
		postProcess: emphasis_post_process
	};
	function link(state, silent) {
		let code, label, res, ref;
		let href = "";
		let title = "";
		let start = state.pos;
		let parseReference = true;
		if (state.src.charCodeAt(state.pos) !== 91) return false;
		const oldPos = state.pos;
		const max = state.posMax;
		const labelStart = state.pos + 1;
		const labelEnd = state.md.helpers.parseLinkLabel(state, state.pos, true);
		if (labelEnd < 0) return false;
		let pos = labelEnd + 1;
		if (pos < max && state.src.charCodeAt(pos) === 40) {
			parseReference = false;
			pos++;
			for (; pos < max; pos++) {
				code = state.src.charCodeAt(pos);
				if (!isSpace(code) && code !== 10) break;
			}
			if (pos >= max) return false;
			start = pos;
			res = state.md.helpers.parseLinkDestination(state.src, pos, state.posMax);
			if (res.ok) {
				href = state.md.normalizeLink(res.str);
				if (state.md.validateLink(href)) pos = res.pos;
				else href = "";
				start = pos;
				for (; pos < max; pos++) {
					code = state.src.charCodeAt(pos);
					if (!isSpace(code) && code !== 10) break;
				}
				res = state.md.helpers.parseLinkTitle(state.src, pos, state.posMax);
				if (pos < max && start !== pos && res.ok) {
					title = res.str;
					pos = res.pos;
					for (; pos < max; pos++) {
						code = state.src.charCodeAt(pos);
						if (!isSpace(code) && code !== 10) break;
					}
				}
			}
			if (pos >= max || state.src.charCodeAt(pos) !== 41) parseReference = true;
			pos++;
		}
		if (parseReference) {
			if (typeof state.env.references === "undefined") return false;
			if (pos < max && state.src.charCodeAt(pos) === 91) {
				start = pos + 1;
				pos = state.md.helpers.parseLinkLabel(state, pos);
				if (pos >= 0) label = state.src.slice(start, pos++);
				else pos = labelEnd + 1;
			} else pos = labelEnd + 1;
			if (!label) label = state.src.slice(labelStart, labelEnd);
			label = normalizeReference(label);
			ref = state.env.references[label];
			if (!ref) {
				state.pos = oldPos;
				return false;
			}
			href = ref.href;
			title = ref.title;
		}
		if (!silent) {
			state.pos = labelStart;
			state.posMax = labelEnd;
			const token_o = state.push("link_open", "a", 1);
			const attrs = [["href", href]];
			token_o.attrs = attrs;
			if (title) attrs.push(["title", title]);
			if (label) {
				const meta = Object.create(null);
				meta.label = label;
				token_o.meta = meta;
			}
			state.linkLevel++;
			state.md.inline.tokenize(state);
			state.linkLevel--;
			state.push("link_close", "a", -1);
		}
		state.pos = pos;
		state.posMax = max;
		return true;
	}
	function image(state, silent) {
		let code, content, label, pos, ref, res, title, start;
		let href = "";
		const oldPos = state.pos;
		const max = state.posMax;
		if (state.src.charCodeAt(state.pos) !== 33) return false;
		if (state.src.charCodeAt(state.pos + 1) !== 91) return false;
		const labelStart = state.pos + 2;
		const labelEnd = state.md.helpers.parseLinkLabel(state, state.pos + 1, false);
		if (labelEnd < 0) return false;
		pos = labelEnd + 1;
		if (pos < max && state.src.charCodeAt(pos) === 40) {
			pos++;
			for (; pos < max; pos++) {
				code = state.src.charCodeAt(pos);
				if (!isSpace(code) && code !== 10) break;
			}
			if (pos >= max) return false;
			start = pos;
			res = state.md.helpers.parseLinkDestination(state.src, pos, state.posMax);
			if (res.ok) {
				href = state.md.normalizeLink(res.str);
				if (state.md.validateLink(href)) pos = res.pos;
				else href = "";
			}
			start = pos;
			for (; pos < max; pos++) {
				code = state.src.charCodeAt(pos);
				if (!isSpace(code) && code !== 10) break;
			}
			res = state.md.helpers.parseLinkTitle(state.src, pos, state.posMax);
			if (pos < max && start !== pos && res.ok) {
				title = res.str;
				pos = res.pos;
				for (; pos < max; pos++) {
					code = state.src.charCodeAt(pos);
					if (!isSpace(code) && code !== 10) break;
				}
			} else title = "";
			if (pos >= max || state.src.charCodeAt(pos) !== 41) {
				state.pos = oldPos;
				return false;
			}
			pos++;
		} else {
			if (typeof state.env.references === "undefined") return false;
			if (pos < max && state.src.charCodeAt(pos) === 91) {
				start = pos + 1;
				pos = state.md.helpers.parseLinkLabel(state, pos);
				if (pos >= 0) label = state.src.slice(start, pos++);
				else pos = labelEnd + 1;
			} else pos = labelEnd + 1;
			if (!label) label = state.src.slice(labelStart, labelEnd);
			label = normalizeReference(label);
			ref = state.env.references[label];
			if (!ref) {
				state.pos = oldPos;
				return false;
			}
			href = ref.href;
			title = ref.title;
		}
		if (!silent) {
			content = state.src.slice(labelStart, labelEnd);
			const tokens = [];
			state.md.inline.parse(content, state.md, state.env, tokens);
			const token = state.push("image", "img", 0);
			const attrs = [["src", href], ["alt", ""]];
			token.attrs = attrs;
			token.children = tokens;
			token.content = content;
			if (title) attrs.push(["title", title]);
			if (label) {
				const meta = Object.create(null);
				meta.label = label;
				token.meta = meta;
			}
		}
		state.pos = pos;
		state.posMax = max;
		return true;
	}
	var EMAIL_RE = /^([a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*)$/;
	var AUTOLINK_RE = /^([a-zA-Z][a-zA-Z0-9+.-]{1,31}):([^<>\x00-\x20]*)$/;
	function autolink(state, silent) {
		let pos = state.pos;
		if (state.src.charCodeAt(pos) !== 60) return false;
		const start = state.pos;
		const max = state.posMax;
		for (;;) {
			if (++pos >= max) return false;
			const ch = state.src.charCodeAt(pos);
			if (ch === 60) return false;
			if (ch === 62) break;
		}
		const url = state.src.slice(start + 1, pos);
		if (AUTOLINK_RE.test(url)) {
			const fullUrl = state.md.normalizeLink(url);
			if (!state.md.validateLink(fullUrl)) return false;
			if (!silent) {
				const token_o = state.push("link_open", "a", 1);
				token_o.attrs = [["href", fullUrl]];
				token_o.markup = "autolink";
				token_o.info = "auto";
				const token_t = state.push("text", "", 0);
				token_t.content = state.md.normalizeLinkText(url);
				const token_c = state.push("link_close", "a", -1);
				token_c.markup = "autolink";
				token_c.info = "auto";
			}
			state.pos += url.length + 2;
			return true;
		}
		if (EMAIL_RE.test(url)) {
			const fullUrl = state.md.normalizeLink(`mailto:${url}`);
			if (!state.md.validateLink(fullUrl)) return false;
			if (!silent) {
				const token_o = state.push("link_open", "a", 1);
				token_o.attrs = [["href", fullUrl]];
				token_o.markup = "autolink";
				token_o.info = "auto";
				const token_t = state.push("text", "", 0);
				token_t.content = state.md.normalizeLinkText(url);
				const token_c = state.push("link_close", "a", -1);
				token_c.markup = "autolink";
				token_c.info = "auto";
			}
			state.pos += url.length + 2;
			return true;
		}
		return false;
	}
	function isLinkOpen$2(str) {
		return /^<a[>\s]/i.test(str);
	}
	function isLinkClose$2(str) {
		return /^<\/a\s*>/i.test(str);
	}
	function isLetter(ch) {
		const lc = ch | 32;
		return lc >= 97 && lc <= 122;
	}
	function scanSpecial(state, pos) {
		const src = state.src;
		let start;
		let terminator;
		if (src.startsWith("<!--", pos)) {
			if (src.startsWith(">", pos + 4)) return pos + 5;
			if (src.startsWith("->", pos + 4)) return pos + 6;
			start = pos + 4;
			terminator = "-->";
		} else if (src.startsWith("<![CDATA[", pos)) {
			start = pos + 9;
			terminator = "]]>";
		} else if (src.charCodeAt(pos + 1) === 63) {
			start = pos + 2;
			terminator = "?>";
		} else if (isLetter(src.charCodeAt(pos + 2))) {
			start = pos + 3;
			terminator = ">";
		} else return -1;
		if (state.skipHtmlSpecial) return -1;
		const end = src.indexOf(terminator, start);
		if (end < 0) {
			state.skipHtmlSpecial = true;
			return -1;
		}
		return end + terminator.length;
	}
	function html_inline(state, silent) {
		if (!state.md.options.html) return false;
		const max = state.posMax;
		const pos = state.pos;
		if (state.src.charCodeAt(pos) !== 60 || pos + 2 >= max) return false;
		let end;
		const ch = state.src.charCodeAt(pos + 1);
		if (ch === 33 || ch === 63) end = scanSpecial(state, pos);
		else if (ch === 47 || isLetter(ch)) {
			const match = state.src.slice(pos).match(HTML_OPEN_CLOSE_TAG_RE);
			end = match ? pos + match[0].length : -1;
		} else return false;
		if (end < 0) return false;
		if (!silent) {
			const token = state.push("html_inline", "", 0);
			token.content = state.src.slice(pos, end);
			if (isLinkOpen$2(token.content)) state.linkLevel++;
			if (isLinkClose$2(token.content)) state.linkLevel--;
		}
		state.pos = end;
		return true;
	}
	var DIGITAL_RE = /^&#((?:x[a-f0-9]{1,6}|[0-9]{1,7}));/i;
	var NAMED_RE = /^&([a-z][a-z0-9]{1,31});/i;
	function entity(state, silent) {
		const pos = state.pos;
		const max = state.posMax;
		if (state.src.charCodeAt(pos) !== 38) return false;
		if (pos + 1 >= max) return false;
		if (state.src.charCodeAt(pos + 1) === 35) {
			const match = state.src.slice(pos).match(DIGITAL_RE);
			if (match) {
				if (!silent) {
					const code = match[1][0].toLowerCase() === "x" ? parseInt(match[1].slice(1), 16) : parseInt(match[1], 10);
					const token = state.push("text_special", "", 0);
					token.content = isValidEntityCode(code) ? fromCodePoint(code) : fromCodePoint(65533);
					token.markup = match[0];
					token.info = "entity";
				}
				state.pos += match[0].length;
				return true;
			}
		} else {
			const match = state.src.slice(pos).match(NAMED_RE);
			if (match) {
				const decoded = decodeHTMLStrict(match[0]);
				if (decoded !== match[0]) {
					if (!silent) {
						const token = state.push("text_special", "", 0);
						token.content = decoded;
						token.markup = match[0];
						token.info = "entity";
					}
					state.pos += match[0].length;
					return true;
				}
			}
		}
		return false;
	}
	function processDelimiters(delimiters) {
		const openersBottom = {};
		const max = delimiters.length;
		if (!max) return;
		let headerIdx = 0;
		let lastTokenIdx = -2;
		const jumps = [];
		for (let closerIdx = 0; closerIdx < max; closerIdx++) {
			const closer = delimiters[closerIdx];
			jumps.push(0);
			if (delimiters[headerIdx].marker !== closer.marker || lastTokenIdx !== closer.token - 1) headerIdx = closerIdx;
			lastTokenIdx = closer.token;
			closer.length = closer.length || 0;
			if (!closer.close) continue;
			if (!openersBottom.hasOwnProperty(closer.marker)) openersBottom[closer.marker] = [
				-1,
				-1,
				-1,
				-1,
				-1,
				-1
			];
			const minOpenerIdx = openersBottom[closer.marker][(closer.open ? 3 : 0) + closer.length % 3];
			let openerIdx = headerIdx - jumps[headerIdx] - 1;
			let newMinOpenerIdx = openerIdx;
			for (; openerIdx > minOpenerIdx; openerIdx -= jumps[openerIdx] + 1) {
				const opener = delimiters[openerIdx];
				if (opener.marker !== closer.marker) continue;
				if (opener.open && opener.end < 0) {
					let isOddMatch = false;
					if (opener.close || closer.open) {
						if ((opener.length + closer.length) % 3 === 0) {
							if (opener.length % 3 !== 0 || closer.length % 3 !== 0) isOddMatch = true;
						}
					}
					if (!isOddMatch) {
						const lastJump = openerIdx > 0 && !delimiters[openerIdx - 1].open ? jumps[openerIdx - 1] + 1 : 0;
						jumps[closerIdx] = closerIdx - openerIdx + lastJump;
						jumps[openerIdx] = lastJump;
						closer.open = false;
						opener.end = closerIdx;
						opener.close = false;
						newMinOpenerIdx = -1;
						lastTokenIdx = -2;
						break;
					}
				}
			}
			if (newMinOpenerIdx !== -1) openersBottom[closer.marker][(closer.open ? 3 : 0) + (closer.length || 0) % 3] = newMinOpenerIdx;
		}
	}
	function link_pairs(state) {
		const tokens_meta = state.tokens_meta;
		const max = state.tokens_meta.length;
		processDelimiters(state.delimiters);
		for (let curr = 0; curr < max; curr++) {
			var _tokens_meta$curr;
			const delimiters = (_tokens_meta$curr = tokens_meta[curr]) === null || _tokens_meta$curr === void 0 ? void 0 : _tokens_meta$curr.delimiters;
			if (delimiters) processDelimiters(delimiters);
		}
	}
	function fragments_join(state) {
		let curr, last;
		let level = 0;
		const tokens = state.tokens;
		const max = state.tokens.length;
		for (curr = last = 0; curr < max; curr++) {
			if (tokens[curr].nesting < 0) level--;
			tokens[curr].level = level;
			if (tokens[curr].nesting > 0) level++;
			if (tokens[curr].type === "text" && curr + 1 < max && tokens[curr + 1].type === "text") tokens[curr + 1].content = tokens[curr].content + tokens[curr + 1].content;
			else {
				if (curr !== last) tokens[last] = tokens[curr];
				last++;
			}
		}
		if (curr !== last) tokens.length = last;
	}
	var _rules = [
		["text", text],
		["linkify", linkify],
		["newline", newline$1],
		["escape", escape],
		["backticks", backtick],
		["strikethrough", strikethrough_default.tokenize],
		["emphasis", emphasis_default.tokenize],
		["link", link],
		["image", image],
		["autolink", autolink],
		["html_inline", html_inline],
		["entity", entity]
	];
	var _rules2 = [
		["balance_pairs", link_pairs],
		["strikethrough", strikethrough_default.postProcess],
		["emphasis", emphasis_default.postProcess],
		["fragments_join", fragments_join]
	];
	/**
	* Tokenizes paragraph content.
	*/
	var ParserInline = class {
		constructor() {
			_defineProperty(
				this,
				/**
				* {@link Ruler} instance. Keep configuration of inline rules.
				*/
				"ruler",
				new Ruler$1()
			);
			_defineProperty(
				this,
				/**
				* {@link Ruler} instance. Second ruler used for post-processing
				* (e.g. in emphasis-like rules).
				*/
				"ruler2",
				new Ruler$1()
			);
			_defineProperty(this, "State", StateInline);
			for (let i = 0; i < _rules.length; i++) this.ruler.push(_rules[i][0], _rules[i][1]);
			for (let i = 0; i < _rules2.length; i++) this.ruler2.push(_rules2[i][0], _rules2[i][1]);
		}
		skipToken(state) {
			const pos = state.pos;
			const rules = this.ruler.getRules("");
			const len = rules.length;
			const maxNesting = state.md.options.maxNesting;
			const cache = state.cache;
			if (typeof cache[pos] !== "undefined") {
				state.pos = cache[pos];
				return;
			}
			let ok = false;
			if (state.level < maxNesting) for (let i = 0; i < len; i++) {
				state.level++;
				ok = rules[i](state, true);
				state.level--;
				if (ok) {
					if (pos >= state.pos) throw new Error("inline rule didn't increment state.pos");
					break;
				}
			}
			else state.pos = state.posMax;
			if (!ok) state.pos++;
			cache[pos] = state.pos;
		}
		tokenize(state) {
			const rules = this.ruler.getRules("");
			const len = rules.length;
			const end = state.posMax;
			const maxNesting = state.md.options.maxNesting;
			while (state.pos < end) {
				const prevPos = state.pos;
				let ok = false;
				if (state.level < maxNesting) for (let i = 0; i < len; i++) {
					ok = rules[i](state, false);
					if (ok) {
						if (prevPos >= state.pos) throw new Error("inline rule didn't increment state.pos");
						break;
					}
				}
				if (ok) {
					if (state.pos >= end) break;
					continue;
				}
				state.pending += state.src[state.pos++];
			}
			if (state.pending) state.pushPending();
		}
		/**
		* Process input string and push inline tokens into `outTokens`
		*/
		parse(str, md, env, outTokens) {
			const state = new this.State(str, md, env, outTokens);
			this.tokenize(state);
			const rules = this.ruler2.getRules("");
			const len = rules.length;
			for (let i = 0; i < len; i++) rules[i](state);
		}
	};
	var config = {
		default: {
			options: {
				html: false,
				xhtmlOut: false,
				breaks: false,
				langPrefix: "language-",
				linkify: false,
				typographer: false,
				quotes: "“”‘’",
				highlight: null,
				maxNesting: 100
			},
			components: {
				core: {},
				block: {},
				inline: {}
			}
		},
		zero: {
			options: {
				html: false,
				xhtmlOut: false,
				breaks: false,
				langPrefix: "language-",
				linkify: false,
				typographer: false,
				quotes: "“”‘’",
				highlight: null,
				maxNesting: 20
			},
			components: {
				core: { rules: [
					"normalize",
					"block",
					"strip_references",
					"inline",
					"text_join"
				] },
				block: { rules: ["paragraph"] },
				inline: {
					rules: ["text"],
					rules2: ["balance_pairs", "fragments_join"]
				}
			}
		},
		commonmark: {
			options: {
				html: true,
				xhtmlOut: true,
				breaks: false,
				langPrefix: "language-",
				linkify: false,
				typographer: false,
				quotes: "“”‘’",
				highlight: null,
				maxNesting: 20
			},
			components: {
				core: { rules: [
					"normalize",
					"block",
					"strip_references",
					"inline",
					"text_join"
				] },
				block: { rules: [
					"blockquote",
					"code",
					"fence",
					"heading",
					"hr",
					"html_block",
					"lheading",
					"list",
					"reference",
					"paragraph"
				] },
				inline: {
					rules: [
						"autolink",
						"backticks",
						"emphasis",
						"entity",
						"escape",
						"html_inline",
						"image",
						"link",
						"newline",
						"text"
					],
					rules2: [
						"balance_pairs",
						"emphasis",
						"fragments_join"
					]
				}
			}
		}
	};
	var BAD_PROTO_RE = /^(vbscript|javascript|file|data):/;
	var GOOD_DATA_RE = /^data:image\/(gif|png|jpeg|webp);/;
	var RECODE_HOSTNAME_FOR = [
		"http:",
		"https:",
		"mailto:"
	];
	/**
	* Parses Markdown into tokens and renders them to HTML.
	*
	* @category Main
	*/
	var MarkdownIt = class {
		/**
		* Link validation function. CommonMark allows too much in links. By default
		* we disable `javascript:`, `vbscript:`, `file:` schemas, and almost all `data:...` schemas
		* except some embedded image types.
		*
		* You can change this behaviour:
		*
		* @example
		* ```javascript
		* import MarkdownIt from 'markdown-it'
		* const md = new MarkdownIt()
		*
		* // enable everything
		* md.validateLink = function () { return true; }
		* ```
		*/
		validateLink(url) {
			const str = url.trim().toLowerCase();
			return BAD_PROTO_RE.test(str) ? GOOD_DATA_RE.test(str) : true;
		}
		/**
		* Function used to encode link url to a machine-readable format,
		* which includes url-encoding, punycode, etc.
		*/
		normalizeLink(url) {
			const parsed = urlParse(url, true);
			if (parsed.hostname) {
				if (!parsed.protocol || RECODE_HOSTNAME_FOR.indexOf(parsed.protocol) >= 0) try {
					parsed.hostname = punycode.toASCII(parsed.hostname);
				} catch (er) {}
			}
			if (parsed.auth) parsed.auth = encode$1(parsed.auth);
			if (parsed.hostname) parsed.hostname = encode$1(parsed.hostname);
			if (parsed.pathname) parsed.pathname = encode$1(parsed.pathname);
			if (parsed.search) parsed.search = encode$1(parsed.search);
			if (parsed.hash) parsed.hash = encode$1(parsed.hash);
			return format(parsed);
		}
		/**
		* Function used to decode link url to a human-readable format`
		*/
		normalizeLinkText(url) {
			const parsed = urlParse(url, true);
			if (parsed.hostname) {
				if (!parsed.protocol || RECODE_HOSTNAME_FOR.indexOf(parsed.protocol) >= 0) try {
					parsed.hostname = punycode.toUnicode(parsed.hostname);
				} catch (er) {}
			}
			return decode$1(format(parsed), decode$1.defaultChars + "%");
		}
		constructor(...args) {
			_defineProperty(
				this,
				/**
				* Instance of {@link ParserInline}. You may need it to add new rules when
				* writing plugins. For simple rules control use {@link MarkdownIt.disable}
				* and {@link MarkdownIt.enable}.
				*/
				"inline",
				new ParserInline()
			);
			_defineProperty(
				this,
				/**
				* Instance of {@link ParserBlock}. You may need it to add new rules when
				* writing plugins. For simple rules control use {@link MarkdownIt.disable}
				* and {@link MarkdownIt.enable}.
				*/
				"block",
				new ParserBlock()
			);
			_defineProperty(
				this,
				/**
				* Instance of {@link ParserCore} chain executor. You may need it to add new
				* rules when writing plugins. For simple rules control use
				* {@link MarkdownIt.disable} and {@link MarkdownIt.enable}.
				*/
				"core",
				new ParserCore()
			);
			_defineProperty(
				this,
				/**
				* Instance of {@link Renderer}. Use it to modify output look. Or to add rendering
				* rules for new token types, generated by plugins.
				*
				* See {@link Renderer} docs and
				* [source code](https://github.com/markdown-it/markdown-it/blob/master/src/renderer.ts).
				*
				* @example
				* ```javascript
				* import MarkdownIt from 'markdown-it'
				* const md = new MarkdownIt()
				*
				* function myToken(tokens, idx, options, env, self) {
				*   //...
				*   return result;
				* };
				*
				* md.renderer.rules['my_token'] = myToken
				* ```
				*/
				"renderer",
				new Renderer()
			);
			_defineProperty(
				this,
				/**
				* [linkify-it](https://github.com/markdown-it/linkify-it) instance.
				* Used by [linkify](https://github.com/markdown-it/markdown-it/blob/master/src/rules_core/linkify.ts)
				* rule.
				*/
				"linkify",
				new LinkifyIt()
			);
			_defineProperty(
				this,
				/**
				* Assorted utility functions, useful to write plugins. See details
				* [here](https://github.com/markdown-it/markdown-it/blob/master/src/common/utils.ts).
				*/
				"utils",
				utils_exports
			);
			_defineProperty(
				this,
				/**
				* Link components parser functions, useful to write plugins. See details
				* [here](https://github.com/markdown-it/markdown-it/blob/master/src/helpers).
				*/
				"helpers",
				Object.assign({}, helpers_exports)
			);
			const [presetNameOrOptions, options] = args;
			if (typeof presetNameOrOptions === "string") {
				this.configure(presetNameOrOptions);
				if (options) this.set(options);
			} else {
				this.configure("default");
				this.set(presetNameOrOptions || {});
			}
		}
		/**
		* Set parser options (in the same format as in constructor). Probably, you
		* will never need it, but you can change options after constructor call.
		*
		* __Note:__ To achieve the best possible performance, don't modify a
		* `markdown-it` instance options on the fly. If you need multiple configurations
		* it's best to create multiple instances and initialize each with separate
		* config.
		*
		* @example
		* ```javascript
		* import MarkdownIt from 'markdown-it'
		*
		* const md = new MarkdownIt()
		*   .set({ html: true, breaks: true })
		*   .set({ typographer: true })
		* ```
		*/
		set(options) {
			Object.assign(this.options, options);
			return this;
		}
		/**
		* Batch load of all options and compenent settings. This is internal method,
		* and you probably will not need it. But if you will - see available presets
		* and data structure [here](https://github.com/markdown-it/markdown-it/tree/master/src/presets)
		*
		* We strongly recommend to use presets instead of direct config loads. That
		* will give better compatibility with next versions.
		*/
		configure(presets) {
			let p;
			if (typeof presets === "string") {
				const presetName = presets;
				p = config[presetName];
				if (!p) throw new Error(`Wrong 'markdown-it' preset "${presetName}", check name`);
			} else p = presets;
			if (!p) throw new Error("Wrong `markdown-it` preset, can't be empty");
			if (p.options) this.options = { ...p.options };
			const components = p.components;
			if (components) {
				var _components$inline;
				[
					"core",
					"block",
					"inline"
				].forEach((name) => {
					var _components$name;
					const rules = (_components$name = components[name]) === null || _components$name === void 0 ? void 0 : _components$name.rules;
					if (rules) this[name].ruler.enableOnly(rules);
				});
				const rules2 = (_components$inline = components.inline) === null || _components$inline === void 0 ? void 0 : _components$inline.rules2;
				if (rules2) this.inline.ruler2.enableOnly(rules2);
			}
			return this;
		}
		/**
		* Enable list or rules. It will automatically find appropriate components,
		* containing rules with given names. If rule not found, and `ignoreInvalid`
		* not set - throws exception.
		*
		* @example
		* ```javascript
		* import MarkdownIt from 'markdown-it'
		*
		* const md = new MarkdownIt()
		*   .enable(['sub', 'sup'])
		*   .disable('smartquotes')
		* ```
		*/
		enable(list, ignoreInvalid = false) {
			let result = [];
			if (!Array.isArray(list)) list = [list];
			[
				"core",
				"block",
				"inline"
			].forEach((chain) => {
				result = result.concat(this[chain].ruler.enable(list, true));
			});
			result = result.concat(this.inline.ruler2.enable(list, true));
			const missed = list.filter((name) => result.indexOf(name) < 0);
			if (missed.length && !ignoreInvalid) throw new Error(`MarkdownIt. Failed to enable unknown rule(s): ${missed}`);
			return this;
		}
		/**
		* The same as {@link MarkdownIt.enable}, but turn specified rules off.
		*/
		disable(list, ignoreInvalid = false) {
			let result = [];
			if (!Array.isArray(list)) list = [list];
			[
				"core",
				"block",
				"inline"
			].forEach((chain) => {
				result = result.concat(this[chain].ruler.disable(list, true));
			});
			result = result.concat(this.inline.ruler2.disable(list, true));
			const missed = list.filter((name) => result.indexOf(name) < 0);
			if (missed.length && !ignoreInvalid) throw new Error(`MarkdownIt. Failed to disable unknown rule(s): ${missed}`);
			return this;
		}
		/**
		* Load specified plugin with given params into current parser instance.
		* It's just a sugar to call `plugin(md, params)` with curring.
		*
		* @example
		* ```javascript
		* import MarkdownIt from 'markdown-it'
		* import iterator from 'markdown-it-for-inline'
		*
		* const md = new MarkdownIt()
		*   .use(iterator, 'foo_replace', 'text', function (tokens, idx) {
		*     tokens[idx].content = tokens[idx].content.replace(/foo/g, 'bar')
		*   })
		* ```
		*/
		use(plugin, ...params) {
			plugin.apply(plugin, [this, ...params]);
			return this;
		}
		/**
		* Parse input string and return list of block tokens (special token type
		* "inline" will contain list of inline tokens). You should not call this
		* method directly, until you write custom renderer (for example, to produce
		* AST).
		*
		* `env` is used to pass data between "distributed" rules and return additional
		* metadata like reference info, needed for the renderer. It also can be used to
		* inject data in specific cases. Usually, you will be ok to pass `{}`,
		* and then pass updated object to renderer.
		*/
		parse(src, env) {
			if (typeof src !== "string") throw new Error("Input data should be a String");
			const state = new this.core.State(src, this, env);
			this.core.process(state);
			return state.tokens;
		}
		/**
		* Render markdown string into html. It does all magic for you :).
		*
		* `env` can be used to inject additional metadata (`{}` by default).
		* But you will not need it with high probability. See also comment
		* in {@link MarkdownIt.parse}.
		*/
		render(src, env = {}) {
			return this.renderer.render(this.parse(src, env), this.options, env);
		}
		/**
		* The same as {@link MarkdownIt.parse} but skip all block rules. It returns
		* the block tokens list with the single `inline` element, containing parsed
		* inline tokens in `children` property. Also updates `env` object.
		*/
		parseInline(src, env) {
			const state = new this.core.State(src, this, env);
			state.inlineMode = true;
			this.core.process(state);
			return state.tokens;
		}
		/**
		* Similar to {@link MarkdownIt.render} but for single paragraph content.
		* Result will NOT be wrapped into `<p>` tags.
		*/
		renderInline(src, env = {}) {
			return this.renderer.render(this.parseInline(src, env), this.options, env);
		}
	};
	_defineProperty(MarkdownIt, "Token", Token);
	_defineProperty(MarkdownIt, "Ruler", Ruler$1);
	_defineProperty(MarkdownIt, "Renderer", Renderer);
	_defineProperty(MarkdownIt, "ParserCore", ParserCore);
	_defineProperty(MarkdownIt, "StateCore", StateCore);
	_defineProperty(MarkdownIt, "ParserBlock", ParserBlock);
	_defineProperty(MarkdownIt, "StateBlock", StateBlock);
	_defineProperty(MarkdownIt, "ParserInline", ParserInline);
	_defineProperty(MarkdownIt, "StateInline", StateInline);
	/**
	* Default package export.
	*
	* For backward compatibility, the {@link MarkdownIt} class is wrapped so
	* legacy code can call it without `new`. New code should instantiate it as a
	* regular class with `new`. The compatibility wrapper may be removed in a
	* future release.
	*
	* @category Main
	*/
	var MarkdownItCallable = callable(MarkdownIt);

// ../discourse/pretty-text/guid.ts
	var guid_exports = /* @__PURE__ */ __exportAll$1({ default: () => guid_default });
	/**
	* Generates a random version 4 UUID.
	*
	* @returns A UUID string such as `3b241101-e2bb-4255-8caf-4136c566a962`.
	*/
	function guid_default() {
		let d = (/* @__PURE__ */ new Date()).getTime();
		if (window.performance && typeof window.performance.now === "function") d += performance.now();
		return "xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx".replace(/[xy]/g, function(c) {
			const r = (d + Math.random() * 16) % 16 | 0;
			d = Math.floor(d / 16);
			return (c === "x" ? r : r & 3 | 8).toString(16);
		});
	}

// ../discourse/app/lib/case-converter.js
	var case_converter_exports = /* @__PURE__ */ __exportAll$1({
		camelCaseToDash: () => camelCaseToDash,
		camelCaseToSnakeCase: () => camelCaseToSnakeCase,
		snakeCaseToCamelCase: () => snakeCaseToCamelCase
	});
	function snakeCaseToCamelCase(str) {
		return str.replace(/_([a-z])/g, (match, letter) => letter.toUpperCase());
	}
	function camelCaseToDash(str) {
		return str.replace(/([a-zA-Z])(?=[A-Z])/g, "$1-").toLowerCase();
	}
	function camelCaseToSnakeCase(str) {
		return str.replace(/([a-zA-Z])(?=[A-Z])/g, "$1_").toLowerCase();
	}

// ../discourse-markdown-it/src/features/bbcode-block.js
	var bbcode_block_exports = /* @__PURE__ */ __exportAll$1({
		QUOTATION_MARKS: () => QUOTATION_MARKS,
		applyDataAttributes: () => applyDataAttributes,
		parseBBCodeTag: () => parseBBCodeTag,
		setup: () => setup$20,
		stripQuotationMarks: () => stripQuotationMarks
	});
	let isWhiteSpace$1;
	let escapeHtml;
	function applyDataAttributes(token, attributes, defaultName) {
		const { _default, ...attrs } = attributes;
		if (_default && defaultName) attrs[defaultName] = _default;
		for (let key of Object.keys(attrs).sort()) {
			const value = escapeHtml(attrs[key]);
			key = camelCaseToDash(key.replace(/[^a-z0-9-]/gi, ""));
			if (value && key && key.length > 1) token.attrSet(`data-${key}`, value);
		}
	}
	function trailingSpaceOnly(src, start, max) {
		for (let i = start; i < max; i++) {
			const code = src.charCodeAt(i);
			if (code === 10) return true;
			if (!isWhiteSpace$1(code)) return false;
		}
		return true;
	}
	const QUOTATION_MARKS = [
		`""`,
		`''`,
		`«»`,
		`“”`,
		`””`,
		`‘’`,
		`„“`,
		`‚’`,
		`‹›`
	];
	const QUOTATION_MARKS_PATTERN = new RegExp(`[${QUOTATION_MARKS.join("")}]`, "g");
	const stripQuotationMarks = (value) => (value || "").replace(QUOTATION_MARKS_PATTERN, "");
	const QUOTATION_MARKS_NO_MATCH = QUOTATION_MARKS.map(([a, b]) => `${a}[^${b}]+${b}`).join("|");
	const QUOTATION_MARKS_WITH_MATCH = QUOTATION_MARKS.map(([a, b]) => `${a}([^${b}]+)${b}`).join("|");
	const BBCODE_CLOSING_TAG_REGEXP = /^\[\/([-\w]+)\]/i;
	const BBCODE_QUOTE_OR_DETAILS_TAG_REGEXP = new RegExp(`^\\[(quote|details)=([^${QUOTATION_MARKS.join("")}].+?)\\]`, "i");
	const BBCODE_TAG_REGEXP = new RegExp(`^\\[(?:(?:[-\\w]+(?:=(?:${QUOTATION_MARKS_NO_MATCH}|[^\\s\\]]+))?)+\\s*)+`, "i");
	const BBCODE_ATTR_REGEXP = new RegExp(`([-\\w]+)(?:=(?:${QUOTATION_MARKS_WITH_MATCH}|([^\\s\\]]+)))?`, "gi");
	function parseBBCodeTag(src, start, max, multiline) {
		let m;
		const text = src.slice(start, max);
		m = BBCODE_CLOSING_TAG_REGEXP.exec(text);
		if (m && m[0] && m[1]) {
			if (multiline && !trailingSpaceOnly(src, start + m[0].length, max)) return null;
			return {
				tag: m[1].toLowerCase(),
				closing: true,
				length: m[0].length
			};
		}
		m = BBCODE_QUOTE_OR_DETAILS_TAG_REGEXP.exec(text);
		if (m && m[0] && m[1] && m[2]) {
			if (multiline && !trailingSpaceOnly(src, start + m[0].length, max)) return null;
			return {
				tag: m[1],
				length: m[0].length,
				attrs: { _default: m[2] }
			};
		}
		m = BBCODE_TAG_REGEXP.exec(text);
		const bbcode = m ? m[0] : null;
		if (!bbcode) return null;
		if (text.length <= bbcode.length || text[bbcode.length] !== "]") return null;
		const r = {};
		while (m = BBCODE_ATTR_REGEXP.exec(bbcode)) {
			const [, key, ...v] = m;
			const value = v.find(Boolean);
			if (!key) return null;
			if (!r.tag) {
				r.tag = key.toLowerCase();
				r.length = bbcode.length + 1;
				if (m.index === 1) {
					r.attrs = {};
					if (value) r.attrs["_default"] = value.trim();
				} else return null;
			} else if (r.attrs) r.attrs[key] = value?.trim() || "";
			else return null;
		}
		if (r.tag) {
			if (multiline && !trailingSpaceOnly(src, start + bbcode.length + 1, max)) return null;
			return r;
		}
		return null;
	}
	function buildBlockCloseTagMatches(state, fromLine, endLine) {
		const matches = /* @__PURE__ */ new Map();
		const stacks = /* @__PURE__ */ new Map();
		let reachableEnd = endLine;
		for (let line = fromLine; line < endLine; line++) {
			const start = state.bMarks[line] + state.tShift[line];
			const max = state.eMarks[line];
			if (start < max && state.sCount[line] < state.blkIndent) {
				reachableEnd = line;
				break;
			}
			if (91 !== state.src.charCodeAt(start)) continue;
			if (state.sCount[line] - state.blkIndent >= 4) continue;
			const tag = parseBBCodeTag(state.src, start, max, true);
			if (!tag) continue;
			if (tag.closing) {
				const stack = stacks.get(tag.tag);
				if (stack && stack.length > 0) {
					tag.line = line;
					tag.block = true;
					matches.set(stack.pop(), tag);
				}
			} else {
				let stack = stacks.get(tag.tag);
				if (!stack) {
					stack = [];
					stacks.set(tag.tag, stack);
				}
				stack.push(line);
			}
		}
		return {
			matches,
			endLine: reachableEnd
		};
	}
	function findBlockCloseTag(state, openTag, startLine, endLine) {
		const openLine = startLine - 1;
		let cache = state.bbcodeBlockCloseTags;
		if (!cache || openLine < cache.fromLine || openLine >= cache.endLine) {
			const built = buildBlockCloseTagMatches(state, openLine, endLine);
			cache = {
				fromLine: openLine,
				endLine: Math.max(built.endLine, openLine + 1),
				matches: built.matches
			};
			state.bbcodeBlockCloseTags = cache;
		}
		const closeTag = cache.matches.get(openLine);
		if (!closeTag || closeTag.tag !== openTag.tag || closeTag.line >= endLine) return;
		return closeTag;
	}
	function scopeBlockCloseTagCache(md) {
		const tokenize = md.block.tokenize;
		md.block.tokenize = function(state, startLine, endLine) {
			const parentCache = state.bbcodeBlockCloseTags;
			state.bbcodeBlockCloseTags = null;
			try {
				return tokenize.call(this, state, startLine, endLine);
			} finally {
				state.bbcodeBlockCloseTags = parentCache;
			}
		};
	}
	function findInlineCloseTag(state, openTag, start, max) {
		let closeTag;
		let possibleTag = false;
		for (let j = max - 1; j > start; j--) if (!possibleTag) {
			if (state.src.charCodeAt(j) === 93) {
				possibleTag = true;
				continue;
			}
			if (!isWhiteSpace$1(state.src.charCodeAt(j))) break;
		} else if (state.src.charCodeAt(j) === 91) {
			closeTag = parseBBCodeTag(state.src, j, max);
			if (!closeTag || closeTag.tag !== openTag.tag || !closeTag.closing) closeTag = null;
			else {
				closeTag.start = j;
				break;
			}
		}
		return closeTag;
	}
	function applyBBCode(state, startLine, endLine, silent, md) {
		let nextLine, oldParent, oldLineMax, rule, start = state.bMarks[startLine] + state.tShift[startLine], initial = start, max = state.eMarks[startLine];
		if (91 !== state.src.charCodeAt(start)) return false;
		let info = parseBBCodeTag(state.src, start, max);
		if (!info || info.closing) return false;
		let ruleInfo = md.block.bbcode.ruler.getRuleForTag(info.tag);
		if (!ruleInfo) return false;
		rule = ruleInfo.rule;
		if (silent) return true;
		nextLine = startLine;
		let closeTag = findInlineCloseTag(state, info, start + info.length, max);
		if (!closeTag) {
			if (!trailingSpaceOnly(state.src, start + info.length, max)) return false;
			closeTag = findBlockCloseTag(state, info, nextLine + 1, endLine);
		}
		if (!closeTag) return false;
		if (!closeTag.block && closeTag.start + closeTag.length < max) return false;
		nextLine = closeTag.line || startLine;
		oldParent = state.parentType;
		oldLineMax = state.lineMax;
		state.lineMax = nextLine;
		if (rule.replace) {
			let content;
			if (startLine === nextLine) content = state.src.slice(start + info.length, closeTag.start);
			else content = state.getLines(startLine + 1, nextLine, 0, false);
			if (!rule.replace.call(this, state, info, content)) return false;
		} else {
			if (rule.before) rule.before.call(this, state, info, state.src.slice(initial, initial + info.length + 1));
			let wrapTag;
			if (rule.wrap) {
				let token;
				if (typeof rule.wrap === "function") {
					token = new state.Token("wrap_bbcode", "div", 1);
					token.level = state.level + 1;
					if (!rule.wrap(token, info)) return false;
					state.tokens.push(token);
					state.level = token.level;
					wrapTag = token.tag;
				} else {
					let split = rule.wrap.split(".");
					wrapTag = split[0];
					let className = split.slice(1).join(" ");
					token = state.push("wrap_bbcode", wrapTag, 1);
					if (className) token.attrs = [["class", className]];
				}
			}
			let lastToken = state.tokens[state.tokens.length - 1];
			lastToken.map = [startLine, nextLine];
			if (closeTag.block) state.md.block.tokenize(state, startLine + 1, nextLine);
			else {
				let token = state.push("paragraph_open", "p", 1);
				token.map = [startLine, startLine];
				token = state.push("inline", "", 0);
				token.children = [];
				token.map = [startLine, startLine];
				token.content = state.src.slice(start + info.length, closeTag.start);
				state.push("paragraph_close", "p", -1);
			}
			if (rule.wrap) state.push("wrap_bbcode", wrapTag, -1);
			if (rule.after) rule.after.call(this, state, lastToken, state.src.slice(start - 2, start + closeTag.length - 1));
		}
		state.parentType = oldParent;
		state.lineMax = oldLineMax;
		state.line = nextLine + 1;
		return true;
	}
	function setup$20(helper) {
		helper.registerPlugin((md) => {
			isWhiteSpace$1 = md.utils.isWhiteSpace;
			escapeHtml = md.utils.escapeHtml;
			scopeBlockCloseTagCache(md);
			md.block.bbcode.ruler.push("excerpt", {
				tag: "excerpt",
				wrap: "div.excerpt"
			});
			md.block.bbcode.ruler.push("code", {
				tag: "code",
				replace(state, tagInfo, content) {
					let token = state.push("fence", "code", 0);
					token.content = content;
					return true;
				}
			});
			md.block.ruler.after("fence", "bbcode", (state, startLine, endLine, silent) => applyBBCode(state, startLine, endLine, silent, md), { alt: [
				"paragraph",
				"reference",
				"blockquote",
				"list"
			] });
		});
	}

// ../discourse-markdown-it/src/features/text-post-process.js
	var text_post_process_exports = /* @__PURE__ */ __exportAll$1({
		TextPostProcessRuler: () => TextPostProcessRuler,
		hasAllowedBoundaries: () => hasAllowedBoundaries,
		setup: () => setup$19
	});
	const { isPunctChar, isWhiteSpace } = new MarkdownItCallable().utils;
	var TextPostProcessRuler = class {
		constructor() {
			this.rules = [];
		}
		getRules() {
			return this.rules;
		}
		getMatcher() {
			if (this.matcher) return this.matcher;
			this.matcherIndex = [];
			const rules = [];
			const flags = /* @__PURE__ */ new Set("g");
			this.rules.forEach((r) => {
				const matcher = r.rule.matcher;
				rules.push(`(${matcher.source})`);
				matcher.flags.split("").forEach((f) => flags.add(f));
			});
			let i;
			let regexString = "";
			let last = 1;
			for (i = 0; i < rules.length; i++) {
				this.matcherIndex[i] = last;
				if (i === rules.length - 1) break;
				if (i > 0) regexString = regexString + "|";
				regexString = regexString + rules[i];
				let regex = new RegExp(regexString + "|(x)");
				last = "x".match(regex).length - 1;
			}
			this.matcher = new RegExp(rules.join("|"), [...flags].join(""));
			return this.matcher;
		}
		applyRule(buffer, match, state) {
			let i = 0;
			for (; i < this.rules.length; i++) {
				let index = this.matcherIndex[i];
				if (match[index]) {
					this.rules[i].rule.onMatch(buffer, match.slice(index, this.matcherIndex[i + 1]), state, {
						parseBBCodeTag,
						applyDataAttributes
					});
					break;
				}
			}
		}
		push(name, rule) {
			this.rules.push({
				name,
				rule
			});
			this.matcher = null;
		}
	};
	function allowedBoundary(content, index) {
		let code = content.charCodeAt(index);
		return isWhiteSpace(code) || isPunctChar(String.fromCharCode(code));
	}
	function hasAllowedBoundaries(content, start, end) {
		if (start > 0 && !allowedBoundary(content, start - 1)) return false;
		if (end < content.length && !allowedBoundary(content, end)) return false;
		return true;
	}
	function textPostProcess(content, state, ruler) {
		let result = null;
		let match;
		let pos = 0;
		const matcher = ruler.getMatcher();
		while (match = matcher.exec(content)) {
			if (match.index < pos) break;
			if (!hasAllowedBoundaries(content, match.index, match.index + match[0].length)) continue;
			result = result || [];
			if (match.index > pos) {
				let token = new state.Token("text", "", 0);
				token.content = content.slice(pos, match.index);
				result.push(token);
			}
			ruler.applyRule(result, match, state);
			pos = match.index + match[0].length;
		}
		if (result && pos < content.length) {
			let token = new state.Token("text", "", 0);
			token.content = content.slice(pos);
			result.push(token);
		}
		return result;
	}
	function setup$19(helper) {
		helper.registerPlugin((md) => {
			const ruler = md.core.textPostProcess.ruler;
			const replacer = (content, state) => textPostProcess(content, state, ruler);
			md.core.ruler.push("text-post-process", (state) => md.options.discourse.helpers.textReplace(state, replacer, true));
		});
	}

// ../discourse-markdown-it/src/engine.js
	var engine_exports = /* @__PURE__ */ __exportAll$1({
		ATTACHMENT_CSS_CLASS: () => ATTACHMENT_CSS_CLASS,
		cook: () => cook,
		default: () => makeEngine,
		extractDataAttribute: () => extractDataAttribute,
		unhoistForCooked: () => unhoistForCooked
	});
	function makeEngine(options, markdownItOptions, markdownItRules) {
		const engine = makeMarkdownIt(markdownItOptions, markdownItRules);
		const quotes = options.discourse.limitedSiteSettings.markdownTypographerQuotationMarks;
		if (quotes) engine.options.quotes = quotes.split("|");
		const tlds = options.discourse.limitedSiteSettings.markdownLinkifyTlds || "";
		engine.linkify.tlds(tlds.split("|"));
		engine.linkify.set({ fuzzyLink: true });
		setupUrlDecoding(engine);
		setupHoister(engine);
		setupImageAndPlayableMediaRenderer(engine);
		setupAttachments(engine);
		setupLiteralizeUploadLabels(engine);
		setupBlockBBCode(engine);
		setupInlineBBCode(engine);
		setupTextPostProcessRuler(engine);
		options.engine = engine;
		for (const [feature, callback] of options.pluginCallbacks) if (options.discourse.features[feature]) {
			if (callback === null || callback === void 0) {
				console.log("BAD MARKDOWN CALLBACK FOUND");
				console.log(`FEATURE IS: ${feature}`);
			}
			engine.use(callback);
		}
		options.markdownIt = true;
		options.setup = true;
		if (!options.discourse.sanitizer || !options.sanitizer) {
			const allowLister = new AllowLister(options.discourse);
			options.allowListed.forEach(([feature, info]) => {
				allowLister.allowListFeature(feature, info);
			});
			options.allowLister = allowLister;
			options.sanitizer = options.discourse.sanitizer = options.discourse.sanitize ? (a) => sanitize(a, allowLister) : (a) => a;
		}
	}
	function cook(raw, options) {
		options.discourse.hoisted ??= {};
		const rendered = options.engine.render(raw);
		let cooked = options.discourse.sanitizer(rendered).trim();
		cooked = unhoistForCooked(options.discourse.hoisted, cooked);
		return cooked;
	}
	function makeMarkdownIt(markdownItOptions, markdownItRules) {
		if (markdownItRules) return MarkdownItCallable("zero", markdownItOptions).enable(markdownItRules);
		else return MarkdownItCallable(markdownItOptions);
	}
	function setupUrlDecoding(engine) {
		engine.utils.lib.mdurl.decode.defaultChars = ";/?:@&=+$,# ";
	}
	function renderHoisted(tokens, idx, options) {
		const content = tokens[idx].content;
		if (content && content.length > 0) {
			let id = guid_default();
			options.discourse.hoisted[id] = content;
			return id;
		} else return "";
	}
	/**
	* Restores the raw HTML that `renderHoisted` set aside, putting each value back
	* where its placeholder stands in the sanitized output.
	*
	* Exported only so tests can pass a hoist map in directly. The placeholders are
	* minted while rendering, so a value holding another value's placeholder cannot
	* be produced through `cook`.
	*
	* @param {Record<string, string>} hoisted - Placeholders mapped to the raw HTML
	*   they stand for. Emptied as the keys are consumed.
	* @param {string} cooked - The sanitized output that holds the placeholders.
	* @returns {string} The output with every placeholder resolved or dropped.
	*/
	function unhoistForCooked(hoisted, cooked) {
		const keys = Object.keys(hoisted);
		if (keys.length) {
			let found = true;
			const keysRegExp = new RegExp(keys.join("|"), "g");
			const unhoist = function(key) {
				cooked = cooked.replace(/<[^>]*>/g, (tag) => tag.replace(keysRegExp, ""));
				cooked = cooked.replace(new RegExp(key, "g"), function() {
					found = true;
					return hoisted[key];
				});
				delete hoisted[key];
			};
			while (found) {
				found = false;
				keys.forEach(unhoist);
			}
		}
		return cooked;
	}
	function setupHoister(engine) {
		engine.renderer.rules.html_raw = renderHoisted;
	}
	function extractDataAttribute(str) {
		let sep = str.indexOf("=");
		if (sep === -1) return null;
		const key = `data-${str.slice(0, sep)}`.toLowerCase();
		if (!/^[A-Za-z]+[\w\-\:\.]*$/.test(key)) return null;
		return [key, str.slice(sep + 1)];
	}
	function videoHTML(token) {
		const src = token.attrGet("src");
		const origSrc = token.attrGet("data-orig-src");
		return `<div class="video-placeholder-container" data-video-src="${src}" ${origSrc !== null ? `data-orig-src="${origSrc}"` : ""}>
  </div>`;
	}
	function audioHTML(token) {
		const src = token.attrGet("src");
		const origSrc = token.attrGet("data-orig-src");
		return `<audio preload="metadata" controls>
    <source src="${src}" ${origSrc !== null ? `data-orig-src="${origSrc}"` : ""}>
    <a href="${src}">${src}</a>
  </audio>`;
	}
	const IMG_SIZE_REGEX = /^([1-9][0-9]*)x([1-9][0-9]*)(\s*,\s*(x?)([1-9][0-9]{0,2})([%x]?))?$/;
	function isKnownImageSuffix(segment) {
		return segment === "video" || segment === "audio" || segment === "thumbnail" || IMG_SIZE_REGEX.test(segment) || !!extractDataAttribute(segment);
	}
	function renderImageOrPlayableMedia(tokens, idx, options, env, slf) {
		const token = tokens[idx];
		const split = slf.renderInlineAsText(token.children, options, env).split("|");
		let suffixStart = split.length;
		while (suffixStart > 1 && isKnownImageSuffix(split[suffixStart - 1])) suffixStart--;
		const altText = split.slice(0, suffixStart).join("|");
		const suffixes = split.slice(suffixStart);
		if (suffixes[0] === "video") {
			if (options.discourse.previewing && !options.discourse.limitedSiteSettings.enableDiffhtmlPreview) {
				const origSrc = token.attrGet("data-orig-src") || token.attrGet("src");
				return `<div class="onebox-placeholder-container" data-orig-src-id="${origSrc.substring(origSrc.lastIndexOf("/") + 1).split(".")[0]}">
        <span class="placeholder-icon video"></span>
      </div>`;
			} else return videoHTML(token);
		} else if (suffixes[0] === "audio") return audioHTML(token);
		for (let i = 0, match, data; i < suffixes.length; ++i) if ((match = suffixes[i].match(IMG_SIZE_REGEX)) && match[1] && match[2]) {
			let width = match[1];
			let height = match[2];
			if (match[5] && match[6] && match[6] === "%") {
				let percent = parseFloat(match[5]) / 100;
				width = parseInt(width * percent, 10);
				height = parseInt(height * percent, 10);
			}
			if (match[5] && match[6] && match[6] === "x") {
				let wr = parseFloat(match[5]) / width;
				width = parseInt(match[5], 10);
				height = parseInt(height * wr, 10);
			}
			if (match[5] && match[4] && match[4] === "x" && !match[6]) {
				let hr = parseFloat(match[5]) / height;
				height = parseInt(match[5], 10);
				width = parseInt(width * hr, 10);
			}
			if (token.attrIndex("width") === -1) token.attrs.push(["width", width]);
			if (token.attrIndex("height") === -1) token.attrs.push(["height", height]);
			if (options.discourse.previewing && match[6] !== "x" && match[4] !== "x") token.attrs.push(["class", "resizable"]);
		} else if (data = extractDataAttribute(suffixes[i])) token.attrs.push(data);
		else if (suffixes[i] === "thumbnail") token.attrs.push(["data-thumbnail", "true"]);
		if (altText === "") token.attrSet("role", "presentation");
		else token.attrSet("alt", altText);
		return slf.renderToken(tokens, idx, options);
	}
	function setupImageAndPlayableMediaRenderer(engine) {
		engine.renderer.rules.image = renderImageOrPlayableMedia;
	}
	const ATTACHMENT_CSS_CLASS = "attachment";
	function renderAttachment(tokens, idx, options, env, slf) {
		const linkToken = tokens[idx];
		let lastTextToken = null;
		for (let i = idx + 1; i < tokens.length; i++) {
			if (tokens[i].type === "link_close") break;
			if (tokens[i].type === "text" && tokens[i].content) lastTextToken = tokens[i];
		}
		if (lastTextToken) {
			const split = lastTextToken.content.split("|");
			const contentSplit = [];
			for (let i = 0, data; i < split.length; ++i) if (split[i] === "attachment") linkToken.attrs.unshift(["class", split[i]]);
			else if (data = extractDataAttribute(split[i])) linkToken.attrs.push(data);
			else contentSplit.push(split[i]);
			if (contentSplit.length > 0) lastTextToken.content = contentSplit.join("|");
		}
		return slf.renderToken(tokens, idx, options);
	}
	function setupAttachments(engine) {
		engine.renderer.rules.link_open = renderAttachment;
	}
	const EMPHASIS_MARKUP = /^[_*~]+$/;
	function reconstructLiteralLabel(tokens) {
		let result = "";
		for (const token of tokens) if (token.type === "text" || token.type === "text_special") result += token.content;
		else if (token.type === "code_inline") {
			const markup = token.markup || "`";
			result += `${markup}${token.content}${markup}`;
		} else if (token.type.endsWith("_open") || token.type.endsWith("_close")) {
			const markup = token.markup || "";
			if (EMPHASIS_MARKUP.test(markup)) result += markup;
		} else if (token.type === "softbreak" || token.type === "hardbreak") result += " ";
		else if (token.children) result += reconstructLiteralLabel(token.children);
		return result;
	}
	function literalizeUploadLabels(state) {
		for (const block of state.tokens) {
			const children = block.children;
			if (!children) continue;
			for (let i = 0; i < children.length; i++) {
				const token = children[i];
				if (token.type === "image") {
					if (token.attrGet("src")?.startsWith("upload://")) {
						const literal = reconstructLiteralLabel(token.children);
						const text = new state.Token("text", "", 0);
						text.content = literal;
						token.children = [text];
						token.content = literal;
					}
				} else if (token.type === "link_open" && token.attrGet("href")?.startsWith("upload://")) {
					let j = i + 1;
					while (j < children.length && children[j].type !== "link_close") j++;
					if (j > i + 1) {
						const literal = reconstructLiteralLabel(children.slice(i + 1, j));
						const text = new state.Token("text", "", 0);
						text.content = literal;
						children.splice(i + 1, j - i - 1, text);
					}
				}
			}
		}
	}
	function setupLiteralizeUploadLabels(engine) {
		engine.core.ruler.push("literalize_upload_labels", literalizeUploadLabels);
	}
	var Ruler = class {
		constructor() {
			this.rules = [];
		}
		getRules() {
			return this.rules;
		}
		getRuleForTag(tag) {
			this.ensureCache();
			if (this.cache.hasOwnProperty(tag)) return this.cache[tag];
		}
		ensureCache() {
			if (this.cache) return;
			this.cache = {};
			for (let i = this.rules.length - 1; i >= 0; i--) {
				let info = this.rules[i];
				this.cache[info.rule.tag] = info;
			}
		}
		push(name, rule) {
			this.rules.push({
				name,
				rule
			});
			this.cache = null;
		}
	};
	function setupBlockBBCode(engine) {
		engine.block.bbcode = { ruler: new Ruler() };
	}
	function setupInlineBBCode(engine) {
		engine.inline.bbcode = { ruler: new Ruler() };
	}
	function setupTextPostProcessRuler(engine) {
		engine.core.textPostProcess = { ruler: new TextPostProcessRuler() };
	}

// shims/i18n.js
	var i18n_exports = /* @__PURE__ */ __exportAll$1({
		default: () => I18n,
		i18n: () => i18n
	});
	const I18n = { t: (a, b) => __Ruby.t(a, b) };
	const i18n = I18n.t;

// ../discourse-markdown-it/src/features/anchor.js
	var anchor_exports = /* @__PURE__ */ __exportAll$1({ setup: () => setup$18 });
	function setup$18(helper) {
		if (helper.getOptions().previewing) return;
		helper.allowList(["a[aria-label]"]);
		helper.registerPlugin((md) => {
			md.core.ruler.push("anchor", (state) => {
				const postId = helper.getOptions().postId;
				for (let idx = 0, lvl = 0, headingId = 0; idx < state.tokens.length; idx++) {
					if (state.tokens[idx].type === "blockquote_open" || state.tokens[idx].type === "bbcode_open" && state.tokens[idx].tag === "aside") ++lvl;
					else if (state.tokens[idx].type === "blockquote_close" || state.tokens[idx].type === "bbcode_close" && state.tokens[idx].tag === "aside") --lvl;
					if (lvl > 0 || state.tokens[idx].type !== "heading_open") continue;
					const linkOpen = new state.Token("link_open", "a", 1);
					const linkClose = new state.Token("link_close", "a", -1);
					let slug = state.tokens[idx + 1].content.toLowerCase().replace(/\s+/g, "-").replace(/[^\w\-]+/g, "").replace(/\-\-+/g, "-").replace(/^-+/, "").replace(/-+$/, "");
					if (slug.match(/^[^a-z]/)) slug = `h-${slug}`;
					slug = `${slug || "h"}-${++headingId}`;
					if (postId) slug = `p-${postId}-${slug}`;
					linkOpen.attrSet("name", slug);
					linkOpen.attrSet("class", "anchor");
					linkOpen.attrSet("href", "#" + slug);
					linkOpen.attrSet("aria-label", i18n("post.heading_anchor"));
					state.tokens[idx + 1].children.unshift(linkClose);
					state.tokens[idx + 1].children.unshift(linkOpen);
				}
			});
		});
	}

// ../discourse-markdown-it/src/features/bbcode-inline.js
	var bbcode_inline_exports = /* @__PURE__ */ __exportAll$1({ setup: () => setup$17 });
	function tokenizeBBCode(state, silent, ruler) {
		let pos = state.pos;
		if (silent || state.src.charCodeAt(pos) !== 91) return false;
		const tagMatch = /^\[\/?([-\w]+)/.exec(state.src.slice(pos, state.posMax));
		const ruleInfo = tagMatch && ruler.getRuleForTag(tagMatch[1].toLowerCase());
		if (!ruleInfo) return false;
		const tagInfo = parseBBCodeTag(state.src, pos, state.posMax);
		if (!tagInfo) return false;
		let rule, i;
		rule = ruleInfo.rule;
		if (rule.replace) {
			if (tagInfo.closing) return false;
			let closeTag = "[/" + tagInfo.tag + "]";
			let found = false;
			i = state.src.indexOf("[/", state.pos + tagInfo.length);
			while (i !== -1 && i <= state.posMax - closeTag.length) {
				if (state.src.slice(i, i + closeTag.length).toLowerCase() === closeTag) {
					found = true;
					break;
				}
				i = state.src.indexOf("[/", i + 1);
			}
			if (!found) return false;
			let content = state.src.slice(state.pos + tagInfo.length, i);
			if (rule.replace(state, tagInfo, content)) {
				state.pos = i + closeTag.length;
				return true;
			} else return false;
		} else {
			tagInfo.rule = rule;
			if (tagInfo.closing && state.tokens.at(-1)?.meta === "bbcode") state.push("text", "", 0);
			let token = state.push("text", "", 0);
			token.content = state.src.slice(pos, pos + tagInfo.length);
			token.meta = "bbcode";
			state.delimiters.push({
				bbInfo: tagInfo,
				marker: "bb" + tagInfo.tag,
				open: !tagInfo.closing,
				close: !!tagInfo.closing,
				token: state.tokens.length - 1,
				level: state.level,
				end: -1
			});
			state.pos = pos + tagInfo.length;
			return true;
		}
	}
	function processBBCode(state, silent) {
		let i, startDelim, endDelim, tagInfo, delimiters = state.delimiters, max = delimiters.length;
		if (silent) return;
		for (i = 0; i < max - 1; i++) {
			startDelim = delimiters[i];
			tagInfo = startDelim.bbInfo;
			if (!tagInfo) continue;
			if (startDelim.end === -1) continue;
			endDelim = delimiters[startDelim.end];
			let tag, className;
			const startToken = state.tokens[startDelim.token];
			const endToken = state.tokens[endDelim.token];
			if (typeof tagInfo.rule.wrap === "function") {
				let content = "";
				for (let j = startDelim.token + 1; j < endDelim.token; j++) {
					let inner = state.tokens[j];
					if (inner.type === "text" && inner.meta !== "bbcode") content += inner.content;
				}
				tagInfo.rule.wrap(startToken, endToken, tagInfo, content, state);
				continue;
			} else {
				let split = tagInfo.rule.wrap.split(".");
				tag = split[0];
				className = split.slice(1).join(" ");
			}
			startToken.type = "bbcode_" + tagInfo.tag + "_open";
			startToken.tag = tag;
			if (className) startToken.attrs = [["class", className]];
			startToken.nesting = 1;
			startToken.markup = startToken.content;
			startToken.content = "";
			endToken.type = "bbcode_" + tagInfo.tag + "_close";
			endToken.tag = tag;
			endToken.nesting = -1;
			endToken.markup = startToken.content;
			endToken.content = "";
		}
		return false;
	}
	function setup$17(helper) {
		helper.allowList([
			"span.bbcode-b",
			"span.bbcode-i",
			"span.bbcode-u",
			"span.bbcode-s"
		]);
		helper.registerOptions((opts) => {
			opts.features["bbcode-inline"] = true;
		});
		helper.registerPlugin((md) => {
			const ruler = md.inline.bbcode.ruler;
			md.inline.ruler.push("bbcode-inline", (state, silent) => tokenizeBBCode(state, silent, ruler));
			md.inline.ruler2.before("fragments_join", "bbcode-inline", processBBCode);
			ruler.push("code", {
				tag: "code",
				replace(state, tagInfo, content) {
					let token;
					token = state.push("code_inline", "code", 0);
					token.content = content;
					return true;
				}
			});
			const simpleUrlRegex = /^https?:\/\//;
			ruler.push("url", {
				tag: "url",
				replace(state, tagInfo, content) {
					let token;
					let tokens = [];
					md.inline.parse(content, state.md, state.env, tokens);
					let url = tagInfo.attrs["_default"];
					if (!url) for (let i = 0; i < tokens.length; i++) {
						token = tokens[i];
						if (token.type === "link_open") {
							for (let j = 0; j < token.attrs.length; j++) if (token.attrs[j][0] === "href") {
								url = token.attrs[j][1];
								break;
							}
							if (url) break;
						}
						if (token.type === "text") {
							url = token.content;
							break;
						}
					}
					if (md.linkify) {
						let match = null;
						if (url && !url.includes(" ")) {
							match = md.linkify.matchAtStart(url);
							if (!match) match = md.linkify.matchAtStart("https://" + url);
						}
						if (match) url = match.url;
						else url = null;
					} else if (!url.match(simpleUrlRegex)) url = "https://" + url;
					if (url) {
						token = state.push("link_open", "a", 0);
						token.attrs = ["href", url];
						token.attrs = [["href", url], ["data-bbcode", "true"]];
						token.content = "";
						token.nesting = 1;
					}
					for (let i = 0; i < tokens.length; i++) {
						token = tokens[i];
						if (token.type === "link_open" || token.type === "link_close") {} else state.tokens.push(token);
					}
					if (url) {
						token = state.push("link_close", "a", 0);
						token.nesting = -1;
						token.content = "";
					}
					return true;
				}
			});
			ruler.push("email", {
				tag: "email",
				replace(state, tagInfo, content) {
					let token;
					const email = tagInfo.attrs["_default"] || content;
					token = state.push("link_open", "a", 1);
					token.attrs = [["href", "mailto:" + email], ["data-bbcode", "true"]];
					token = state.push("text", "", 0);
					token.content = content;
					state.push("link_close", "a", -1);
					return true;
				}
			});
			ruler.push("image", {
				tag: "img",
				replace(state, tagInfo, content) {
					let token = state.push("image", "img", 0);
					token.attrs = [["src", content], ["alt", ""]];
					token.children = [];
					return true;
				}
			});
			ruler.push("bold", {
				tag: "b",
				wrap: "span.bbcode-b"
			});
			ruler.push("italic", {
				tag: "i",
				wrap: "span.bbcode-i"
			});
			ruler.push("underline", {
				tag: "u",
				wrap: "span.bbcode-u"
			});
			ruler.push("strike", {
				tag: "s",
				wrap: "span.bbcode-s"
			});
		});
	}

// ../discourse/pretty-text/censored-words.ts
	var censored_words_exports = /* @__PURE__ */ __exportAll$1({
		censor: () => censor,
		censorFn: () => censorFn
	});
	/**
	* Builds a function that censors the given words in a text.
	*
	* Each letter of a censored word is replaced with the replacement letter.
	*
	* @param regexpList - The censored words. When empty or missing, the returned
	*   function returns the text unchanged.
	* @param replacementLetter - The HTML that replaces each letter.
	* @returns A function that returns the censored text.
	*/
	function censorFn(regexpList, replacementLetter = "&#9632;") {
		if (regexpList?.length) {
			const censorRegexps = regexpList.map((entry) => {
				const [regexp, options] = Object.entries(entry)[0];
				return new RegExp(regexp, options.case_sensitive ? "gu" : "gui");
			});
			return function(text) {
				censorRegexps.forEach((censorRegexp) => {
					text = text.replace(censorRegexp, (fullMatch, ...groupMatches) => {
						const stringMatch = groupMatches.find((g) => typeof g === "string");
						return fullMatch.replace(stringMatch, new Array(stringMatch.length + 1).join(replacementLetter));
					});
				});
				return text;
			};
		}
		return function(t) {
			return t;
		};
	}
	/**
	* Censors the given words in a text.
	*
	* @param text - The text to censor.
	* @param censoredRegexp - The censored words.
	* @param replacementLetter - The HTML that replaces each letter.
	* @returns The censored text.
	*/
	function censor(text, censoredRegexp, replacementLetter) {
		return censorFn(censoredRegexp, replacementLetter)(text);
	}

// ../discourse-markdown-it/src/features/censored.js
	var censored_exports = /* @__PURE__ */ __exportAll$1({ setup: () => setup$16 });
	function recurse(tokens, apply) {
		for (const token of tokens) {
			if (token.type === "html_raw") continue;
			apply(token);
			if (token.children) recurse(token.children, apply);
		}
	}
	function censorTree(state, censor) {
		if (!state.tokens) return;
		recurse(state.tokens, (token) => {
			if (token.content) token.content = censor(token.content);
		});
	}
	function setup$16(helper) {
		helper.registerPlugin((md) => {
			const censoredRegexps = md.options.discourse.censoredRegexp;
			if (Array.isArray(censoredRegexps) && censoredRegexps.length > 0) {
				const censor = censorFn(censoredRegexps, String.fromCharCode(9632));
				md.core.ruler.push("censored", (state) => censorTree(state, censor));
			}
		});
	}

// ../discourse-markdown-it/src/ai-badge.js
	var ai_badge_exports = /* @__PURE__ */ __exportAll$1({
		aiBadgeAllowList: () => aiBadgeAllowList,
		aiBadgeAttributes: () => aiBadgeAttributes,
		renderAiBadge: () => renderAiBadge
	});
	function aiBadgeAttributes() {
		return {
			class: "ai-badge",
			"data-ai-label": i18n("post.ai_generated"),
			title: i18n("post.ai_generated_title")
		};
	}
	function renderAiBadge(md) {
		return `<span ${Object.entries(aiBadgeAttributes()).map(([name, value]) => `${name}="${md.utils.escapeHtml(value)}"`).join(" ")}></span>`;
	}
	const aiBadgeAllowList = [
		"span.ai-badge",
		"span[data-ai-label]",
		"span[title]"
	];

// ../discourse-markdown-it/src/features/code.js
	var code_exports = /* @__PURE__ */ __exportAll$1({
		extractTokenInfo: () => extractTokenInfo,
		setup: () => setup$15
	});
	const TEXT_CODE_CLASSES = [
		"text",
		"pre",
		"plain"
	];
	function extractTokenInfo(info, md) {
		if (!info) return;
		const trimmed = info.trim();
		let [, language, options] = trimmed.match(/^(\S*)\s*(.*)/);
		if (/^\s+ai(?:[\s,]|$)/.test(info)) {
			language = "";
			options = trimmed;
		}
		if (!/^[\w+-]*$/i.test(language)) return;
		const ASCII_REGEX = /[^\x00-\x7F]/;
		const extractedData = {
			tag: md.utils.unescapeAll(language.replace(ASCII_REGEX, "")),
			options,
			attributes: {}
		};
		if (options) md.utils.unescapeAll(options.replace(ASCII_REGEX, "")).split(",").forEach((potentialPair) => {
			const option = potentialPair.trim().split(/\s+/)[0];
			const [key, value] = option.split("=");
			if (option === "ai") extractedData.attributes.ai = "true";
			else if (key && key !== "ai" && value) extractedData.attributes[key] = value;
		});
		return extractedData;
	}
	function render(tokens, idx, options, env, slf, md) {
		const token = tokens[idx];
		const escapedContent = md.utils.escapeHtml(token.content);
		const tokenInfo = extractTokenInfo(token.info, md);
		const tag = tokenInfo?.tag || md.options.discourse.defaultCodeLang;
		const attributes = tokenInfo?.attributes || {};
		let className;
		if (TEXT_CODE_CLASSES.includes(tag)) className = "lang-plaintext";
		else if (tag === "auto") className = "lang-auto";
		else {
			className = `lang-${md.utils.escapeHtml(tag)}`;
			attributes["wrap"] = tag;
		}
		const dataAttributes = Object.keys(attributes).map((key) => {
			const value = md.utils.escapeHtml(attributes[key]);
			key = md.utils.escapeHtml(key);
			return `data-code-${key}="${value}"`;
		}).join(" ");
		const badge = attributes.ai === "true" ? renderAiBadge(md) : "";
		return `<pre${dataAttributes ? ` ${dataAttributes}` : ""}>${badge}<code${className ? ` class="${className}"` : ""}>${escapedContent}</code></pre>\n`;
	}
	function setup$15(helper) {
		helper.registerOptions((opts, siteSettings) => {
			opts.defaultCodeLang = siteSettings.default_code_lang;
		});
		helper.allowList(["pre[data-code-*]", ...aiBadgeAllowList]);
		helper.allowList({ custom(tag, name, value) {
			if (tag === "code" && name === "class") return /^lang-[^\s&]+$/.test(value);
		} });
		helper.registerPlugin((md) => {
			md.renderer.rules.fence = (tokens, idx, options, env, slf) => render(tokens, idx, options, env, slf, md);
		});
	}

// ../discourse-markdown-it/src/features/custom-typographer-replacements.js
	var custom_typographer_replacements_exports = /* @__PURE__ */ __exportAll$1({
		RARE_RE: () => RARE_RE,
		SCOPED_ABBR_RE: () => SCOPED_ABBR_RE,
		replaceRareStr: () => replaceRareStr,
		replaceScopedStr: () => replaceScopedStr,
		setup: () => setup$14
	});
	const RARE_RE = /\+-|\.\.\.|\?\?\?\?|!!!!|,,|--|-->|<--|->|<-|<->|<-->/;
	const SCOPED_ABBR_RE = /\((tm|pa)\)/gi;
	let SCOPED_ABBR = {
		pa: "¶",
		tm: "™"
	};
	function replaceFn(match, name) {
		return SCOPED_ABBR[name.toLowerCase()];
	}
	function replaceScoped(inlineTokens) {
		let i, token;
		for (i = inlineTokens.length - 1; i >= 0; i--) {
			token = inlineTokens[i];
			if (token.type === "text") token.content = replaceScopedStr(token.content);
		}
	}
	function replaceScopedStr(str) {
		return str.replace(SCOPED_ABBR_RE, replaceFn);
	}
	function replaceRareStr(str) {
		return str.replace(/\+-/g, "±").replace(/(^|\s)-{1,2}>(\s|$)/gm, " → ").replace(/(^|\s)<-{1,2}(\s|$)/gm, " ← ").replace(/(^|\s)<-{1,2}>(\s|$)/gm, " ↔ ").replace(/\.{3,}/g, "…").replace(/([?!])…/g, "$1..").replace(/([?!]){4,}/g, "$1$1$1").replace(/,{2,}/g, ",").replace(/(^|[^-])---(?=[^-]|$)/gm, "$1—").replace(/(^|\s)--(?=\s|$)/gm, "$1–").replace(/(^|[^-\s])--(?=[^-\s]|$)/gm, "$1–");
	}
	function replaceRare(inlineTokens) {
		let i, token, inside_autolink = 0;
		for (i = inlineTokens.length - 1; i >= 0; i--) {
			token = inlineTokens[i];
			if (token.type === "text" && !inside_autolink) {
				if (RARE_RE.test(token.content)) token.content = replaceRareStr(token.content);
			}
			if (token.type === "link_open" && token.info === "auto") inside_autolink--;
			if (token.type === "link_close" && token.info === "auto") inside_autolink++;
		}
	}
	function replace(state) {
		let blkIdx;
		for (blkIdx = state.tokens.length - 1; blkIdx >= 0; blkIdx--) {
			if (state.tokens[blkIdx].type !== "inline") continue;
			if (SCOPED_ABBR_RE.test(state.tokens[blkIdx].content)) replaceScoped(state.tokens[blkIdx].children);
			if (RARE_RE.test(state.tokens[blkIdx].content)) replaceRare(state.tokens[blkIdx].children);
		}
	}
	function setup$14(helper) {
		helper.registerPlugin((md) => {
			if (md.options.typographer) md.core.ruler.at("replacements", replace);
		});
	}

// ../discourse-markdown-it/src/features/d-wrap.js
	var d_wrap_exports = /* @__PURE__ */ __exportAll$1({ setup: () => setup$13 });
	const WRAP_CLASS = "d-wrap";
	const blockRule = {
		tag: "wrap",
		before(state, tagInfo) {
			let token = state.push("wrap_open", "div", 1);
			token.attrs = [["class", WRAP_CLASS]];
			applyDataAttributes(token, tagInfo.attrs, "wrap");
		},
		after(state) {
			state.push("wrap_close", "div", -1);
		}
	};
	const inlineRule = {
		tag: "wrap",
		replace(state, tagInfo, content) {
			let token = state.push("wrap_open", "span", 1);
			token.attrs = [["class", WRAP_CLASS]];
			applyDataAttributes(token, tagInfo.attrs, "wrap");
			if (content) {
				token = state.push("text", "", 0);
				token.content = content;
			}
			state.push("wrap_close", "span", -1);
			return true;
		}
	};
	function setup$13(helper) {
		helper.registerPlugin((md) => {
			md.inline.bbcode.ruler.push("inline-wrap", inlineRule);
			md.block.bbcode.ruler.push("block-wrap", blockRule);
		});
		helper.allowList([
			`div.${WRAP_CLASS}`,
			`span.${WRAP_CLASS}`,
			"span[data-*]"
		]);
	}

// ../discourse-markdown-it/src/features/emoji.js
	var emoji_exports = /* @__PURE__ */ __exportAll$1({
		resetTranslationTree: () => resetTranslationTree,
		setup: () => setup$12
	});
	const MAX_NAME_LENGTH = 60;
	const ZERO_WIDTH_SPACE = 8203;
	function isValidEmojiPrecedingChar(charCode, state) {
		return state.md.utils.isSpace(charCode) || state.md.utils.isPunctChar(String.fromCharCode(charCode)) || charCode === ZERO_WIDTH_SPACE;
	}
	let translationTree = null;
	function resetTranslationTree() {
		translationTree = null;
	}
	function buildTranslationTree(customEmojiTranslation) {
		let tree = [];
		let lastNode;
		const allTranslations = Object.assign({}, translations, customEmojiTranslation || {});
		Object.keys(allTranslations).forEach((key) => {
			let node = tree;
			for (let i = 0; i < key.length; i++) {
				let code = key.charCodeAt(i);
				let found = false;
				for (let j = 0; j < node.length; j++) if (node[j][0] === code) {
					node = node[j][1];
					found = true;
					break;
				}
				if (!found) {
					let tmp = [code, []];
					node.push(tmp);
					lastNode = tmp;
					node = tmp[1];
				}
			}
			lastNode[2] = allTranslations[key];
		});
		return tree;
	}
	function imageFor(code, opts) {
		code = code.toLowerCase();
		const url = buildEmojiUrl(code, opts);
		if (url) return {
			url,
			title: `:${code}:`,
			classes: isCustomEmoji(code, opts) ? "emoji emoji-custom" : "emoji"
		};
	}
	function getEmojiName(content, pos, state, inlineEmoji) {
		if (content.charCodeAt(pos) !== 58) return;
		if (pos > 0) {
			let prev = content.charCodeAt(pos - 1);
			if (!inlineEmoji && !isValidEmojiPrecedingChar(prev, state)) return;
		}
		pos++;
		if (content.charCodeAt(pos) === 58) return;
		let length = 0;
		while (length < MAX_NAME_LENGTH) {
			length++;
			if (content.charCodeAt(pos + length) === 58) {
				if (content.slice(pos + length + 1, pos + length + 4).match(/t[2-6]:/)) length += 3;
				break;
			}
			if (pos + length > content.length) return;
		}
		if (length === MAX_NAME_LENGTH) return;
		return content.slice(pos, pos + length);
	}
	function getEmojiTokenByName(name, state) {
		let info;
		if (info = imageFor(name, state.md.options.discourse)) {
			let token = new state.Token("emoji", "img", 0);
			token.attrs = [
				["src", info.url],
				["title", info.title],
				["class", info.classes],
				["alt", info.title],
				["loading", "lazy"],
				["width", "20"],
				["height", "20"]
			];
			return token;
		}
	}
	function getEmojiTokenByTranslation(content, pos, state, customEmojiTranslation) {
		translationTree = translationTree || buildTranslationTree(customEmojiTranslation);
		let t = translationTree;
		let start = pos;
		let found = null;
		while (t.length > 0 && pos < content.length) {
			let matched = false;
			let code = content.charCodeAt(pos);
			for (let i = 0; i < t.length; i++) if (t[i][0] === code) {
				matched = true;
				found = t[i][2];
				t = t[i][1];
				break;
			}
			if (!matched) return;
			pos++;
		}
		if (!found) return;
		if (start > 0) {
			if (!isValidEmojiPrecedingChar(content.charAt(start - 1).charCodeAt(0), state)) return;
		}
		if (pos < content.length) {
			let trailing = content.charCodeAt(pos);
			if (!state.md.utils.isSpace(trailing)) return;
		}
		let token = getEmojiTokenByName(found, state);
		if (token) return {
			pos,
			token
		};
	}
	function applyEmoji(content, state, emojiUnicodeReplacer, enableShortcuts, inlineEmoji, customEmojiTranslation, watchedWordsReplace, emojiDenyList) {
		let result = null;
		let start = 0;
		if (emojiUnicodeReplacer) content = emojiUnicodeReplacer(content);
		if (content && watchedWordsReplace) Object.entries(watchedWordsReplace).forEach(([regexpString, options]) => {
			if (content.match(regexpString)) {
				const regex = new RegExp(regexpString, "g");
				content.match(regex).forEach(() => {
					const matchingRegex = regex.exec(content);
					if (matchingRegex) content = content.replace(matchingRegex[1], options.replacement);
				});
			}
		});
		if (content && emojiDenyList?.length > 0) emojiDenyList.forEach((emoji) => {
			const token = `:${emoji}:`;
			if (content.includes(token)) content = content.replaceAll(token, "");
		});
		let end = content.length;
		for (let i = 0; i < content.length - 1; i++) {
			let offset = 0;
			let token = null;
			const name = getEmojiName(content, i, state, inlineEmoji);
			if (name) {
				token = getEmojiTokenByName(name, state);
				if (token) offset = name.length + 2;
			}
			if (enableShortcuts && !token) {
				const info = getEmojiTokenByTranslation(content, i, state, customEmojiTranslation);
				if (info) {
					offset = info.pos - i;
					token = info.token;
				}
			}
			if (token) {
				result = result || [];
				if (i - start > 0) {
					let text = new state.Token("text", "", 0);
					text.content = content.slice(start, i);
					result.push(text);
				}
				result.push(token);
				end = start = i + offset;
				i += offset - 1;
			}
		}
		if (end < content.length) {
			let text = new state.Token("text", "", 0);
			text.content = content.slice(end);
			result.push(text);
		}
		if (result && result.length > 0 && result.length <= 5) {
			if (result[0].type === "emoji" && result[result.length - 1].type === "emoji" && result.filter((r) => r.type === "emoji").length <= 3) {
				let onlyEmojiLine = true;
				let index = 0;
				const checkNextToken = (t) => {
					if (!t) return;
					if (!["emoji", "text"].includes(t.type)) onlyEmojiLine = false;
					if (t.type === "text" && (result[index - 1] && result[index - 1].type !== "emoji" || t.content !== " ")) onlyEmojiLine = false;
					if (onlyEmojiLine) {
						index += 1;
						checkNextToken(result[index]);
					}
				};
				checkNextToken(result[index]);
				if (onlyEmojiLine) result.forEach((r) => {
					if (r.type === "emoji") applyOnlyEmojiClass(r);
				});
			}
		}
		return result;
	}
	function applyOnlyEmojiClass(token) {
		token.attrs.forEach((attr) => {
			if (attr[0] === "class") attr[1] = `${attr[1]} only-emoji`;
		});
	}
	function setup$12(helper) {
		helper.registerOptions((opts, siteSettings, state) => {
			opts.features.emoji = !state.disableEmojis && !!siteSettings.enable_emoji;
			opts.features.emojiShortcuts = !!siteSettings.enable_emoji_shortcuts;
			opts.features.inlineEmoji = !!siteSettings.enable_inline_emoji_translation;
			opts.emojiSet = siteSettings.emoji_set || "";
			opts.customEmoji = state.customEmoji;
			opts.emojiCDNUrl = siteSettings.external_emoji_url;
			opts.emojiDenyList = state.emojiDenyList;
		});
		helper.registerPlugin((md) => {
			md.core.ruler.push("emoji", (state) => md.options.discourse.helpers.textReplace(state, (c, s) => applyEmoji(c, s, md.options.discourse.emojiUnicodeReplacer, md.options.discourse.features.emojiShortcuts, md.options.discourse.features.inlineEmoji, md.options.discourse.customEmojiTranslation, md.options.discourse.watchedWordsReplace, md.options.discourse.emojiDenyList)));
		});
		helper.allowList([
			"img[class=emoji]",
			"img[class=emoji emoji-custom]",
			"img[class=emoji emoji-custom only-emoji]",
			"img[class=emoji only-emoji]",
			"img[loading=lazy]",
			"img[width=20]",
			"img[height=20]"
		]);
	}

// ../discourse-markdown-it/src/features/hashtag-autocomplete.js
	var hashtag_autocomplete_exports = /* @__PURE__ */ __exportAll$1({
		scanHashtags: () => scanHashtags,
		setup: () => setup$11,
		spliceHashtags: () => spliceHashtags
	});
	const MATCHER = /(?<!\/)#([\u00C0-\u1FFF\u2C00-\uD7FF\w:-](?:[\u00C0-\u1FFF\u2C00-\uD7FF\w:.-]{0,99}[\u00C0-\u1FFF\u2C00-\uD7FF\w:-])?)/;
	function scanHashtags(raw) {
		const found = [];
		const matcher = new RegExp(MATCHER.source, "g");
		let match;
		while (match = matcher.exec(raw)) {
			const end = match.index + match[0].length;
			if (!hasAllowedBoundaries(raw, match.index, end)) continue;
			found.push({
				index: match.index,
				length: match[0].length,
				ref: match[1]
			});
		}
		return found;
	}
	function spliceHashtags(raw, replacements) {
		let spliced = "";
		let last = 0;
		scanHashtags(raw).forEach((candidate, i) => {
			const replacement = replacements[i];
			if (replacement === void 0 || replacement === null) return;
			spliced += raw.slice(last, candidate.index) + "#" + replacement;
			last = candidate.index + candidate.length;
		});
		return spliced + raw.slice(last);
	}
	function addHashtag(buffer, matches, state) {
		const options = state.md.options.discourse;
		const slug = matches[1];
		const hashtagLookup = options.hashtagLookup;
		let result;
		if (hashtagLookup) {
			const cache = options.hashtagLookupCache ??= /* @__PURE__ */ new Map();
			const limit = options.hashtagLookupLimit ?? Infinity;
			if (!cache.has(slug) && cache.size < limit) cache.set(slug, hashtagLookup(slug, options.hashtagUserIds ?? options.userId, options.hashtagTypesInPriorityOrder));
			result = cache.get(slug);
		}
		let token;
		if (result) {
			token = new state.Token("link_open", "a", 1);
			token.attrs = [
				["class", "hashtag-cooked"],
				["href", result.relative_url],
				["data-type", result.type],
				["data-slug", result.slug],
				["data-id", result.id]
			];
			if (result.style_type) token.attrs.push(["data-style-type", result.style_type]);
			if (result.style_type === "emoji" && result.emoji) token.attrs.push(["data-emoji", result.emoji]);
			if (result.style_type === "icon" && result.icon) token.attrs.push(["data-icon", result.icon]);
			if (result.slug !== result.ref) token.attrs.push(["data-ref", result.ref]);
			token.block = false;
			buffer.push(token);
			addIconPlaceholder(buffer, state);
			token = new state.Token("span_open", "span", 1);
			token.block = false;
			buffer.push(token);
			token = new state.Token("text", "", 0);
			token.content = result.text;
			buffer.push(token);
			buffer.push(new state.Token("span_close", "span", -1));
			buffer.push(new state.Token("link_close", "a", -1));
		} else {
			token = new state.Token("span_open", "span", 1);
			token.attrs = [["class", "hashtag-raw"]];
			buffer.push(token);
			token = new state.Token("text", "", 0);
			token.content = matches[0];
			buffer.push(token);
			token = new state.Token("span_close", "span", -1);
			buffer.push(token);
		}
	}
	function addIconPlaceholder(buffer, state) {
		let token = new state.Token("span_open", "span", 1);
		token.block = false;
		token.attrs = [["class", "hashtag-icon-placeholder"]];
		buffer.push(token);
		token = new state.Token("svg_open", "svg", 1);
		token.block = false;
		token.attrs = [["class", `fa d-icon d-icon-square-full svg-icon svg-node`]];
		buffer.push(token);
		token = new state.Token("use_open", "use", 1);
		token.block = false;
		token.attrs = [["href", "#square-full"]];
		buffer.push(token);
		buffer.push(new state.Token("use_close", "use", -1));
		buffer.push(new state.Token("svg_close", "svg", -1));
		buffer.push(new state.Token("span_close", "span", -1));
	}
	function setup$11(helper) {
		helper.registerPlugin((md) => {
			const rule = {
				matcher: MATCHER,
				onMatch: addHashtag
			};
			md.core.textPostProcess.ruler.push("hashtag-autocomplete", rule);
		});
		helper.allowList([
			"a.hashtag-cooked",
			"span.hashtag-raw",
			"span.hashtag-icon-placeholder",
			"svg[class=fa d-icon d-icon-square-full svg-icon svg-node]",
			"use[href=#square-full]",
			"a[data-type]",
			"a[data-slug]",
			"a[data-ref]",
			"a[data-id]",
			"a[data-style-type]",
			"a[data-icon]",
			"a[data-emoji]"
		]);
	}

// ../discourse-markdown-it/src/features/html-img.js
	var html_img_exports = /* @__PURE__ */ __exportAll$1({ setup: () => setup$10 });
	const REGEX = /^<img.*\\?>\s*$/i;
	function rule$3(state, startLine, endLine) {
		let nextLine, token, lineText, pos = state.bMarks[startLine] + state.tShift[startLine], max = state.eMarks[startLine];
		if (state.sCount[startLine] - state.blkIndent >= 4) return false;
		if (!state.md.options.html) return false;
		if (state.src.charCodeAt(pos) !== 60) return false;
		let pos1 = state.src.charCodeAt(pos + 1);
		if (pos1 !== 73 && pos1 !== 105) return false;
		lineText = state.src.slice(pos, max);
		if (!REGEX.test(lineText)) return false;
		let lines = [];
		lines.push(lineText);
		nextLine = startLine + 1;
		for (; nextLine < endLine; nextLine++) {
			pos = state.bMarks[nextLine] + state.tShift[nextLine];
			max = state.eMarks[nextLine];
			lineText = state.src.slice(pos, max);
			if (lineText.trim() === "") break;
			if (!REGEX.test(lineText)) break;
			lines.push(lineText);
		}
		state.line = nextLine;
		let oldParentType = state.parentType;
		state.parentType = "paragraph";
		token = state.push("paragraph_open", "p", 1);
		token.map = [startLine, state.line];
		token = state.push("inline", "", 0);
		token.content = lines.join("\n");
		token.map = [startLine, state.line];
		token.children = [];
		state.push("paragraph_close", "p", -1);
		state.parentType = oldParentType;
		return true;
	}
	function setup$10(helper) {
		helper.registerPlugin((md) => {
			md.block.ruler.before("html_block", "html_img", rule$3, { alt: ["fence"] });
		});
	}

// ../discourse-markdown-it/src/features/image-controls.js
	var image_controls_exports = /* @__PURE__ */ __exportAll$1({
		priority: () => 1,
		setup: () => setup$9
	});
	const SCALES = [
		"100",
		"75",
		"50"
	];
	function isUpload(token) {
		return token.content.includes("upload://");
	}
	function hasMetadata(token) {
		return !!token.content.split("|").find((part) => /^\d{1,4}x\d{1,4}(,\s*\d{1,3}%)?$/.test(part));
	}
	function appendMetaData(index, token) {
		const sizePart = token.content.split("|").find((x) => x.match(/\d{1,4}x\d{1,4}(,\s*\d{1,3}%)?/));
		let selectedScale = sizePart && sizePart.split(",").pop().trim().replace("%", "");
		if (!SCALES.find((scale) => scale === selectedScale)) selectedScale = "100";
		token.attrs.push(["data-image-index", index]);
		token.attrs.push(["data-scale", selectedScale]);
	}
	function appendRunLength(tokens) {
		const first = tokens[0];
		if (first?.tag === "img" && first.attrIndex("data-image-index") !== -1) first.attrs.push(["data-image-run", tokens.filter((token) => token.type === "image").length]);
	}
	function rule$2(state) {
		let currentIndex = 0;
		for (let i = 0; i < state.tokens.length; i++) {
			let blockToken = state.tokens[i];
			if (blockToken.tag === "img" && isUpload(blockToken) && hasMetadata(blockToken)) {
				appendMetaData(currentIndex, blockToken);
				currentIndex++;
			}
			if (!blockToken.children) continue;
			for (let j = 0; j < blockToken.children.length; j++) {
				let token = blockToken.children[j];
				if (token.tag === "img" && isUpload(blockToken) && hasMetadata(token)) {
					appendMetaData(currentIndex, token);
					currentIndex++;
				}
			}
			appendRunLength(blockToken.children);
		}
		appendRunLength(state.tokens);
	}
	const priority$1 = 1;
	function setup$9(helper) {
		if (helper.getOptions().previewing) {
			helper.allowList([
				"img[data-image-index]",
				"img[data-image-run]",
				"img[data-scale]"
			]);
			helper.registerPlugin((md) => {
				md.core.ruler.after("upload-protocol", "resize-controls", rule$2);
			});
		}
	}

// ../discourse-markdown-it/src/features/image-grid.js
	var image_grid_exports = /* @__PURE__ */ __exportAll$1({ setup: () => setup$8 });
	const VALID_MODES = /* @__PURE__ */ new Set(["grid", "carousel"]);
	const gridRule = {
		tag: "grid",
		before(state, tagInfo) {
			let token = state.push("bbcode_open", "div", 1);
			token.attrs = [["class", "d-image-grid"]];
			if (tagInfo?.attrs) {
				let { mode } = tagInfo.attrs;
				if (mode && !VALID_MODES.has(mode)) mode = "grid";
				applyDataAttributes(token, { mode });
			}
		},
		after(state) {
			state.push("bbcode_close", "div", -1);
		}
	};
	function setup$8(helper) {
		helper.allowList(["div.d-image-grid", "div.d-image-grid[data-mode]"]);
		helper.registerPlugin((md) => {
			md.block.bbcode.ruler.push("grid", gridRule);
		});
	}

// ../discourse/pretty-text/mentions.ts
	var mentions_exports$1 = /* @__PURE__ */ __exportAll$1({ mentionRegex: () => mentionRegex });
	/**
	* Builds the regular expression that finds `@username` mentions.
	*
	* A match puts the username in the first capture group, or in the second one
	* when the username is a single character.
	*
	* @param unicodeUsernames - Whether usernames may contain any Unicode letter,
	*   mark or digit, rather than only ASCII word characters.
	* @returns The mention regular expression.
	*/
	function mentionRegex(unicodeUsernames) {
		if (unicodeUsernames) try {
			const alnum = "\\p{Alphabetic}\\p{Mark}\\p{Decimal_Number}";
			return new RegExp(`@([${alnum}_][${alnum}._-]{0,58}[${alnum}])|@([${alnum}_])`, "u");
		} catch (e) {
			if (!(e instanceof SyntaxError)) throw e;
			const alnum = /(?:[0-9A-Za-z\xAA\xB5\xBA\xC0-\xD6\xD8-\xF6\xF8-\u02C1\u02C6-\u02D1\u02E0-\u02E4\u02EC\u02EE\u0300-\u0374\u0376\u0377\u037A-\u037D\u037F\u0386\u0388-\u038A\u038C\u038E-\u03A1\u03A3-\u03F5\u03F7-\u0481\u0483-\u052F\u0531-\u0556\u0559\u0560-\u0588\u0591-\u05BD\u05BF\u05C1\u05C2\u05C4\u05C5\u05C7\u05D0-\u05EA\u05EF-\u05F2\u0610-\u061A\u0620-\u0669\u066E-\u06D3\u06D5-\u06DC\u06E1-\u06E8\u06DF-\u06E4\u06ED-\u06F9\u06EA-\u06FC\u06FF\u0710-\u074A\u074D-\u07B1\u07C0-\u07F5\u07FA\u07FD\u0800-\u082D\u0840-\u085B\u0860-\u086A\u08A0-\u08B4\u08B6-\u08BD\u08D3-\u08E1\u08E3-\u0963\u0966-\u096F\u0971-\u0983\u0985-\u098C\u098F\u0990\u0993-\u09A8\u09AA-\u09B0\u09B2\u09B6-\u09B9\u09BC-\u09C4\u09C7\u09C8\u09CB-\u09CE\u09D7\u09DC\u09DD\u09DF-\u09E3\u09E6-\u09F1\u09FC\u09FE\u0A01-\u0A03\u0A05-\u0A0A\u0A0F\u0A10\u0A13-\u0A28\u0A2A-\u0A30\u0A32\u0A33\u0A35\u0A36\u0A38\u0A39\u0A3C\u0A3E-\u0A42\u0A47\u0A48\u0A4B-\u0A4D\u0A51\u0A59-\u0A5C\u0A5E\u0A66-\u0A75\u0A81-\u0A83\u0A85-\u0A8D\u0A8F-\u0A91\u0A93-\u0AA8\u0AAA-\u0AB0\u0AB2\u0AB3\u0AB5-\u0AB9\u0ABC-\u0AC5\u0AC7-\u0AC9\u0ACB-\u0ACD\u0AD0\u0AE0-\u0AE3\u0AE6-\u0AEF\u0AF9-\u0AFF\u0B01-\u0B03\u0B05-\u0B0C\u0B0F\u0B10\u0B13-\u0B28\u0B2A-\u0B30\u0B32\u0B33\u0B35-\u0B39\u0B3C-\u0B44\u0B47\u0B48\u0B4B-\u0B4D\u0B56\u0B57\u0B5C\u0B5D\u0B5F-\u0B63\u0B66-\u0B6F\u0B71\u0B82\u0B83\u0B85-\u0B8A\u0B8E-\u0B90\u0B92-\u0B95\u0B99\u0B9A\u0B9C\u0B9E\u0B9F\u0BA3\u0BA4\u0BA8-\u0BAA\u0BAE-\u0BB9\u0BBE-\u0BC2\u0BC6-\u0BC8\u0BCA-\u0BCD\u0BD0\u0BD7\u0BE6-\u0BEF\u0C00-\u0C0C\u0C0E-\u0C10\u0C12-\u0C28\u0C2A-\u0C39\u0C3D-\u0C44\u0C46-\u0C48\u0C4A-\u0C4D\u0C55\u0C56\u0C58-\u0C5A\u0C60-\u0C63\u0C66-\u0C6F\u0C80-\u0C83\u0C85-\u0C8C\u0C8E-\u0C90\u0C92-\u0CA8\u0CAA-\u0CB3\u0CB5-\u0CB9\u0CBC-\u0CC4\u0CC6-\u0CC8\u0CCA-\u0CCD\u0CD5\u0CD6\u0CDE\u0CE0-\u0CE3\u0CE6-\u0CEF\u0CF1\u0CF2\u0D00-\u0D03\u0D05-\u0D0C\u0D0E-\u0D10\u0D12-\u0D44\u0D46-\u0D48\u0D4A-\u0D4E\u0D54-\u0D57\u0D5F-\u0D63\u0D66-\u0D6F\u0D7A-\u0D7F\u0D82\u0D83\u0D85-\u0D96\u0D9A-\u0DB1\u0DB3-\u0DBB\u0DBD\u0DC0-\u0DC6\u0DCA\u0DCF-\u0DD4\u0DD6\u0DD8-\u0DDF\u0DE6-\u0DEF\u0DF2\u0DF3\u0E01-\u0E3A\u0E40-\u0E4E\u0E50-\u0E59\u0E81\u0E82\u0E84\u0E86-\u0E8A\u0E8C-\u0EA3\u0EA5\u0EA7-\u0EBD\u0EC0-\u0EC4\u0EC6\u0EC8-\u0ECD\u0ED0-\u0ED9\u0EDC-\u0EDF\u0F00\u0F18\u0F19\u0F20-\u0F29\u0F35\u0F37\u0F39\u0F3E-\u0F47\u0F49-\u0F6C\u0F71-\u0F84\u0F86-\u0F97\u0F99-\u0FBC\u0FC6\u1000-\u1049\u1050-\u109D\u10A0-\u10C5\u10C7\u10CD\u10D0-\u10FA\u10FC-\u1248\u124A-\u124D\u1250-\u1256\u1258\u125A-\u125D\u1260-\u1288\u128A-\u128D\u1290-\u12B0\u12B2-\u12B5\u12B8-\u12BE\u12C0\u12C2-\u12C5\u12C8-\u12D6\u12D8-\u1310\u1312-\u1315\u1318-\u135A\u135D-\u135F\u1380-\u138F\u13A0-\u13F5\u13F8-\u13FD\u1401-\u166C\u166F-\u167F\u1681-\u169A\u16A0-\u16EA\u16EE-\u16F8\u1700-\u170C\u170E-\u1714\u1720-\u1734\u1740-\u1753\u1760-\u176C\u176E-\u1770\u1772\u1773\u1780-\u17D3\u17D7\u17DC\u17DD\u17E0-\u17E9\u180B-\u180D\u1810-\u1819\u1820-\u1878\u1880-\u18AA\u18B0-\u18F5\u1900-\u191E\u1920-\u192B\u1930-\u193B\u1946-\u196D\u1970-\u1974\u1980-\u19AB\u19B0-\u19C9\u19D0-\u19D9\u1A00-\u1A1B\u1A20-\u1A5E\u1A60-\u1A7C\u1A7F-\u1A89\u1A90-\u1A99\u1AA7\u1AB0-\u1ABE\u1B00-\u1B4B\u1B50-\u1B59\u1B6B-\u1B73\u1B80-\u1BF3\u1C00-\u1C37\u1C40-\u1C49\u1C4D-\u1C7D\u1C80-\u1C88\u1C90-\u1CBA\u1CBD-\u1CBF\u1CD0-\u1CD2\u1CD4-\u1CFA\u1D00-\u1DF9\u1DFB-\u1F15\u1F18-\u1F1D\u1F20-\u1F45\u1F48-\u1F4D\u1F50-\u1F57\u1F59\u1F5B\u1F5D\u1F5F-\u1F7D\u1F80-\u1FB4\u1FB6-\u1FBC\u1FBE\u1FC2-\u1FC4\u1FC6-\u1FCC\u1FD0-\u1FD3\u1FD6-\u1FDB\u1FE0-\u1FEC\u1FF2-\u1FF4\u1FF6-\u1FFC\u2071\u207F\u2090-\u209C\u20D0-\u20F0\u2102\u2107\u210A-\u2113\u2115\u2119-\u211D\u2124\u2126\u2128\u212A-\u212D\u212F-\u2139\u213C-\u213F\u2145-\u2149\u214E\u2160-\u2188\u24B6-\u24E9\u2C00-\u2C2E\u2C30-\u2C5E\u2C60-\u2CE4\u2CEB-\u2CF3\u2D00-\u2D25\u2D27\u2D2D\u2D30-\u2D67\u2D6F\u2D7F-\u2D96\u2DA0-\u2DA6\u2DA8-\u2DAE\u2DB0-\u2DB6\u2DB8-\u2DBE\u2DC0-\u2DC6\u2DC8-\u2DCE\u2DD0-\u2DD6\u2DD8-\u2DDE\u2DE0-\u2DFF\u2E2F\u3005-\u3007\u3021-\u302F\u3031-\u3035\u3038-\u303C\u3041-\u3096\u3099\u309A\u309D-\u309F\u30A1-\u30FA\u30FC-\u30FF\u3105-\u312F\u3131-\u318E\u31A0-\u31BA\u31F0-\u31FF\u3400-\u4DB5\u4E00-\u9FEF\uA000-\uA48C\uA4D0-\uA4FD\uA500-\uA60C\uA610-\uA62B\uA640-\uA672\uA674-\uA67D\uA67F-\uA6F1\uA717-\uA71F\uA722-\uA788\uA78B-\uA7BF\uA7C2-\uA7C6\uA7F7-\uA827\uA840-\uA873\uA880-\uA8C5\uA8D0-\uA8D9\uA8E0-\uA8F7\uA8FB\uA8FD-\uA92D\uA930-\uA953\uA960-\uA97C\uA980-\uA9C0\uA9CF-\uA9D9\uA9E0-\uA9FE\uAA00-\uAA36\uAA40-\uAA4D\uAA50-\uAA59\uAA60-\uAA76\uAA7A-\uAAC2\uAADB-\uAADD\uAAE0-\uAAEF\uAAF2-\uAAF6\uAB01-\uAB06\uAB09-\uAB0E\uAB11-\uAB16\uAB20-\uAB26\uAB28-\uAB2E\uAB30-\uAB5A\uAB5C-\uAB67\uAB70-\uABEA\uABEC\uABED\uABF0-\uABF9\uAC00-\uD7A3\uD7B0-\uD7C6\uD7CB-\uD7FB\uF900-\uFA6D\uFA70-\uFAD9\uFB00-\uFB06\uFB13-\uFB17\uFB1D-\uFB28\uFB2A-\uFB36\uFB38-\uFB3C\uFB3E\uFB40\uFB41\uFB43\uFB44\uFB46-\uFBB1\uFBD3-\uFD3D\uFD50-\uFD8F\uFD92-\uFDC7\uFDF0-\uFDFB\uFE00-\uFE0F\uFE20-\uFE2F\uFE70-\uFE74\uFE76-\uFEFC\uFF10-\uFF19\uFF21-\uFF3A\uFF41-\uFF5A\uFF66-\uFFBE\uFFC2-\uFFC7\uFFCA-\uFFCF\uFFD2-\uFFD7\uFFDA-\uFFDC]|\uD800[\uDC00-\uDC0B\uDC0D-\uDC26\uDC28-\uDC3A\uDC3C\uDC3D\uDC3F-\uDC4D\uDC50-\uDC5D\uDC80-\uDCFA\uDD40-\uDD74\uDDFD\uDE80-\uDE9C\uDEA0-\uDED0\uDEE0\uDF00-\uDF1F\uDF2D-\uDF4A\uDF50-\uDF7A\uDF80-\uDF9D\uDFA0-\uDFC3\uDFC8-\uDFCF\uDFD1-\uDFD5]|\uD801[\uDC00-\uDC9D\uDCA0-\uDCA9\uDCB0-\uDCD3\uDCD8-\uDCFB\uDD00-\uDD27\uDD30-\uDD63\uDE00-\uDF36\uDF40-\uDF55\uDF60-\uDF67]|\uD802[\uDC00-\uDC05\uDC08\uDC0A-\uDC35\uDC37\uDC38\uDC3C\uDC3F-\uDC55\uDC60-\uDC76\uDC80-\uDC9E\uDCE0-\uDCF2\uDCF4\uDCF5\uDD00-\uDD15\uDD20-\uDD39\uDD80-\uDDB7\uDDBE\uDDBF\uDE00-\uDE03\uDE05\uDE06\uDE0C-\uDE13\uDE15-\uDE17\uDE19-\uDE35\uDE38-\uDE3A\uDE3F\uDE60-\uDE7C\uDE80-\uDE9C\uDEC0-\uDEC7\uDEC9-\uDEE6\uDF00-\uDF35\uDF40-\uDF55\uDF60-\uDF72\uDF80-\uDF91]|\uD803[\uDC00-\uDC48\uDC80-\uDCB2\uDCC0-\uDCF2\uDD00-\uDD27\uDD30-\uDD39\uDF00-\uDF1C\uDF27\uDF30-\uDF50\uDFE0-\uDFF6]|\uD804[\uDC00-\uDC46\uDC66-\uDC6F\uDC82-\uDCBA\uDC7F-\uDC82\uDCD0-\uDCE8\uDCF0-\uDCF9\uDD00-\uDD34\uDD36-\uDD3F\uDD44-\uDD46\uDD50-\uDD73\uDD76\uDD80-\uDDC4\uDDC9-\uDDCC\uDDD0-\uDDDA\uDDDC\uDE00-\uDE11\uDE13-\uDE37\uDE3E\uDE80-\uDE86\uDE88\uDE8A-\uDE8D\uDE8F-\uDE9D\uDE9F-\uDEA8\uDEB0-\uDEEA\uDEF0-\uDEF9\uDF00-\uDF03\uDF05-\uDF0C\uDF0F\uDF10\uDF13-\uDF28\uDF2A-\uDF30\uDF32\uDF33\uDF35-\uDF39\uDF3B-\uDF44\uDF47\uDF48\uDF4B-\uDF4D\uDF50\uDF57\uDF5D-\uDF63\uDF66-\uDF6C\uDF70-\uDF74]|\uD805[\uDC00-\uDC4A\uDC50-\uDC59\uDC5E\uDC5F\uDC80-\uDCC5\uDCC7\uDCD0-\uDCD9\uDD80-\uDDB5\uDDB8-\uDDC0\uDDD8-\uDDDD\uDE00-\uDE40\uDE44\uDE50-\uDE59\uDE80-\uDEB8\uDEC0-\uDEC9\uDF00-\uDF1A\uDF1D-\uDF2B\uDF30-\uDF39]|\uD806[\uDC00-\uDC3A\uDCA0-\uDCE9\uDCFF\uDDA0-\uDDA7\uDDAA-\uDDD7\uDDDA-\uDDE1\uDDE3\uDDE4\uDE00-\uDE3E\uDE47\uDE50-\uDE99\uDE9D\uDEC0-\uDEF8]|\uD807[\uDC00-\uDC08\uDC0A-\uDC36\uDC38-\uDC40\uDC50-\uDC59\uDC72-\uDC8F\uDC92-\uDCA7\uDCA9-\uDCB6\uDD00-\uDD06\uDD08\uDD09\uDD0B-\uDD36\uDD3A\uDD3C\uDD3D\uDD3F-\uDD47\uDD50-\uDD59\uDD60-\uDD65\uDD67\uDD68\uDD6A-\uDD8E\uDD90\uDD91\uDD93-\uDD98\uDDA0-\uDDA9\uDEE0-\uDEF6]|\uD808[\uDC00-\uDF99]|\uD809[\uDC00-\uDC6E\uDC80-\uDD43]|[\uD80C\uD81C-\uD820\uD840-\uD868\uD86A-\uD86C\uD86F-\uD872\uD874-\uD879][\uDC00-\uDFFF]|\uD80D[\uDC00-\uDC2E]|\uD811[\uDC00-\uDE46]|\uD81A[\uDC00-\uDE38\uDE40-\uDE5E\uDE60-\uDE69\uDED0-\uDEED\uDEF0-\uDEF4\uDF00-\uDF36\uDF40-\uDF43\uDF50-\uDF59\uDF63-\uDF77\uDF7D-\uDF8F]|\uD81B[\uDE40-\uDE7F\uDF00-\uDF4A\uDF4F-\uDF87\uDF8F-\uDF9F\uDFE0\uDFE1\uDFE3]|\uD821[\uDC00-\uDFF7]|\uD822[\uDC00-\uDEF2]|\uD82C[\uDC00-\uDD1E\uDD50-\uDD52\uDD64-\uDD67\uDD70-\uDEFB]|\uD82F[\uDC00-\uDC6A\uDC70-\uDC7C\uDC80-\uDC88\uDC90-\uDC99\uDC9D\uDC9E]|\uD834[\uDD65-\uDD69\uDD6D-\uDD72\uDD7B-\uDD82\uDD85-\uDD8B\uDDAA-\uDDAD\uDE42-\uDE44]|\uD835[\uDC00-\uDC54\uDC56-\uDC9C\uDC9E\uDC9F\uDCA2\uDCA5\uDCA6\uDCA9-\uDCAC\uDCAE-\uDCB9\uDCBB\uDCBD-\uDCC3\uDCC5-\uDD05\uDD07-\uDD0A\uDD0D-\uDD14\uDD16-\uDD1C\uDD1E-\uDD39\uDD3B-\uDD3E\uDD40-\uDD44\uDD46\uDD4A-\uDD50\uDD52-\uDEA5\uDEA8-\uDEC0\uDEC2-\uDEDA\uDEDC-\uDEFA\uDEFC-\uDF14\uDF16-\uDF34\uDF36-\uDF4E\uDF50-\uDF6E\uDF70-\uDF88\uDF8A-\uDFA8\uDFAA-\uDFC2\uDFC4-\uDFCB\uDFCE-\uDFFF]|\uD836[\uDE00-\uDE36\uDE3B-\uDE6C\uDE75\uDE84\uDE9B-\uDE9F\uDEA1-\uDEAF]|\uD838[\uDC00-\uDC06\uDC08-\uDC18\uDC1B-\uDC21\uDC23\uDC24\uDC26-\uDC2A\uDD00-\uDD2C\uDD30-\uDD3D\uDD40-\uDD49\uDD4E\uDEC0-\uDEF9]|\uD83A[\uDC00-\uDCC4\uDCD0-\uDCD6\uDD00-\uDD4B\uDD50-\uDD59]|\uD83B[\uDE00-\uDE03\uDE05-\uDE1F\uDE21\uDE22\uDE24\uDE27\uDE29-\uDE32\uDE34-\uDE37\uDE39\uDE3B\uDE42\uDE47\uDE49\uDE4B\uDE4D-\uDE4F\uDE51\uDE52\uDE54\uDE57\uDE59\uDE5B\uDE5D\uDE5F\uDE61\uDE62\uDE64\uDE67-\uDE6A\uDE6C-\uDE72\uDE74-\uDE77\uDE79-\uDE7C\uDE7E\uDE80-\uDE89\uDE8B-\uDE9B\uDEA1-\uDEA3\uDEA5-\uDEA9\uDEAB-\uDEBB]|\uD83C[\uDD30-\uDD49\uDD50-\uDD69\uDD70-\uDD89]|\uD869[\uDC00-\uDED6\uDF00-\uDFFF]|\uD86D[\uDC00-\uDF34\uDF40-\uDFFF]|\uD86E[\uDC00-\uDC1D\uDC20-\uDFFF]|\uD873[\uDC00-\uDEA1\uDEB0-\uDFFF]|\uD87A[\uDC00-\uDFE0]|\uD87E[\uDC00-\uDE1D]|\uDB40[\uDD00-\uDDEF])/.source;
			return new RegExp(`@((?:_|${alnum})(?:[._-]|${alnum}){0,58}${alnum})|@(?:(_|${alnum}))`);
		}
		else return /@(\w[\w.-]{0,58}[^\W_])|@(\w)/;
	}

// ../discourse-markdown-it/src/features/mentions.js
	var mentions_exports = /* @__PURE__ */ __exportAll$1({ setup: () => setup$7 });
	function addMention(buffer, matches, state) {
		let username = matches[1] || matches[2];
		let tag = "span";
		let className = "mention";
		let token = new state.Token("mention_open", tag, 1);
		token.attrs = [["class", className]];
		buffer.push(token);
		token = new state.Token("text", "", 0);
		token.content = "@" + username;
		buffer.push(token);
		token = new state.Token("mention_close", tag, -1);
		buffer.push(token);
	}
	function setup$7(helper) {
		helper.registerOptions((opts, siteSettings) => {
			opts.features.mentions = !!siteSettings.enable_mentions;
			opts.features.unicodeUsernames = !!siteSettings.unicode_usernames;
		});
		helper.registerPlugin((md) => {
			const rule = {
				matcher: mentionRegex(md.options.discourse.unicodeUsernames),
				onMatch: addMention
			};
			md.core.textPostProcess.ruler.push("mentions", rule);
		});
	}

// ../discourse-markdown-it/src/features/newline.js
	var newline_exports = /* @__PURE__ */ __exportAll$1({ setup: () => setup$6 });
	function newline(state, silent) {
		let token, pmax, max, ws, pos = state.pos;
		if (state.src.charCodeAt(pos) !== 10) return false;
		pmax = state.pending.length - 1;
		max = state.posMax;
		if (!silent) {
			if (pmax >= 0 && state.pending.charCodeAt(pmax) === 32) {
				if (pmax >= 1 && state.pending.charCodeAt(pmax - 1) === 32) {
					ws = pmax - 1;
					while (ws >= 1 && state.pending.charCodeAt(ws - 1) === 32) ws--;
					state.pending = state.pending.slice(0, ws);
					token = state.push("hardbreak", "br", 0);
				} else {
					state.pending = state.pending.slice(0, -1);
					token = state.push("softbreak", "br", 0);
				}
			} else token = state.push("softbreak", "br", 0);
		}
		pos++;
		while (pos < max && state.md.utils.isSpace(state.src.charCodeAt(pos))) {
			if (token) token.leading_space = true;
			pos++;
		}
		state.pos = pos;
		return true;
	}
	function setup$6(helper) {
		helper.registerPlugin((md) => {
			md.inline.ruler.at("newline", newline);
		});
	}

// ../discourse/pretty-text/inline-oneboxer.ts
	var inline_oneboxer_exports = /* @__PURE__ */ __exportAll$1({
		applyCachedInlineOnebox: () => applyCachedInlineOnebox,
		applyInlineOneboxes: () => applyInlineOneboxes,
		cachedInlineOnebox: () => cachedInlineOnebox,
		deleteCachedInlineOnebox: () => deleteCachedInlineOnebox,
		resetInlineOneboxCache: () => resetInlineOneboxCache
	});
	const TOO_MANY_REQUESTS = 429;
	const _cache = {};
	/**
	* Looks up the inline oneboxes of the given links and replaces each link's
	* text with its onebox title.
	*
	* The urls are looked up in batches, once each. A rate limited request stops
	* the lookup, and the urls it didn't finish are looked up again on a later
	* call.
	*
	* @param inline - The links to onebox, grouped by url.
	* @param ajax - The function that makes the request.
	* @param opts - The lookup options.
	*/
	async function applyInlineOneboxes(inline, ajax, opts) {
		opts = opts || {};
		const urls = Object.keys(inline).filter((url) => !_cache[url]);
		urls.forEach((url) => {
			_cache[url] = {};
		});
		if (urls.length === 0) return;
		const batchSize = 10;
		for (let i = 0; i < urls.length; i += batchSize) {
			const batch = urls.slice(i, i + batchSize);
			try {
				const loaded = (await ajax("/inline-onebox", { data: {
					urls: batch,
					category_id: opts.categoryId,
					topic_id: opts.topicId
				} }))["inline-oneboxes"].filter((onebox) => onebox.title);
				loaded.forEach((onebox) => {
					_cache[onebox.url] = onebox;
					(inline[onebox.url] || []).forEach((link) => {
						link.innerText = onebox.title;
						link.classList.add("inline-onebox");
						if (onebox.css_class) link.classList.add(onebox.css_class);
						link.classList.remove("inline-onebox-loading");
					});
				});
				if (loaded.length) opts.onLoad?.(loaded);
			} catch (err) {
				if ((err.jqXHR ?? err).status === TOO_MANY_REQUESTS) {
					urls.slice(i).forEach((url) => delete _cache[url]);
					return;
				}
				console.error("Inline onebox request failed", err, batch);
			}
		}
	}
	function cachedInlineOnebox(url) {
		return _cache[url];
	}
	function applyCachedInlineOnebox(url, onebox) {
		return _cache[url] = onebox;
	}
	function deleteCachedInlineOnebox(url) {
		return delete _cache[url];
	}
	function resetInlineOneboxCache() {
		Object.keys(_cache).forEach((url) => delete _cache[url]);
	}

// ../discourse/pretty-text/oneboxer-cache.ts
	var oneboxer_cache_exports = /* @__PURE__ */ __exportAll$1({
		failedCache: () => failedCache,
		localCache: () => localCache,
		lookupCache: () => lookupCache,
		normalize: () => normalize,
		resetFailedCache: () => resetFailedCache,
		resetLocalCache: () => resetLocalCache,
		setFailedCache: () => setFailedCache,
		setLocalCache: () => setLocalCache
	});
	/** The rendered onebox element of each url that loaded, keyed by normalized url. */
	let localCache = {};
	/** The normalized urls whose onebox request failed. */
	let failedCache = {};
	function resetLocalCache() {
		localCache = {};
	}
	function resetFailedCache() {
		failedCache = {};
	}
	function setLocalCache(key, value) {
		localCache[key] = value;
	}
	function setFailedCache(key, value) {
		failedCache[key] = value;
	}
	function normalize(url) {
		return url.replace(/\/$/, "");
	}
	/**
	* Looks up the markup of a onebox that already loaded.
	*
	* @param url - The url of the onebox.
	* @returns The onebox's HTML, or `undefined` when it isn't cached.
	*/
	function lookupCache(url) {
		return localCache[normalize(url)]?.outerHTML;
	}

// ../discourse-markdown-it/src/features/onebox.js
	var onebox_exports = /* @__PURE__ */ __exportAll$1({
		ONEBOX_HREF: () => ONEBOX_HREF,
		hasLeadingSpace: () => hasLeadingSpace,
		isTopLevel: () => isTopLevel,
		setup: () => setup$5
	});
	const ONEBOX = 1;
	const INLINE = 2;
	const NO_ONEBOX_LIMIT = "none";
	const ONEBOX_HREF = /^http|^\/\//i;
	function isTopLevel(href) {
		let split = href.split(/https?:\/\/[^\/]+[\/?]/i);
		return !(split && split[1] && split[1].length > 0);
	}
	function hasLeadingSpace(inlineToken, index) {
		const prev = inlineToken.children[index - 1];
		return index === 0 ? !!inlineToken.leading_space : prev.tag === "br" && !!prev.leading_space;
	}
	function applyOnebox(state, silent) {
		if (silent || !state.tokens) return;
		const { maxOneboxes } = state.md.options.discourse;
		let oneboxes = 0;
		for (let i = 1; i < state.tokens.length; i++) {
			let token = state.tokens[i];
			let prev = state.tokens[i - 1];
			let mode = prev.type === "paragraph_open" && prev.level === 0 ? ONEBOX : INLINE;
			if (token.type === "inline") {
				let children = token.children;
				for (let j = 0; j < children.length - 2; j++) {
					let child = children[j];
					if (child.type === "link_open" && child.markup === "linkify" && child.info === "auto") {
						if (j > children.length - 3) continue;
						if (hasLeadingSpace(token, j)) mode = INLINE;
						else if (j > 0 && children[j - 1].tag !== "br") mode = INLINE;
						let text = children[j + 1];
						let close = children[j + 2];
						let lookahead = children[j + 3];
						if (lookahead && lookahead.tag !== "br") mode = INLINE;
						let attrs = child.attrs;
						if (!attrs || attrs.length !== 1 || attrs[0][0] !== "href") continue;
						let href = attrs[0][1];
						if (!ONEBOX_HREF.test(href)) continue;
						if (!close || close.type !== "link_close") continue;
						if (mode === INLINE && isTopLevel(href)) continue;
						if (oneboxes >= maxOneboxes) continue;
						oneboxes++;
						if (mode === ONEBOX) {
							let cached = lookupCache(attrs[0][1]);
							if (cached) {
								child.type = "html_raw";
								child.content = cached;
								child.inline = true;
								text.type = "html_raw";
								text.content = "";
								text.inline = true;
								close.type = "html_raw";
								close.content = "";
								close.inline = true;
							} else {
								attrs.push(["class", "onebox"]);
								attrs.push(["target", "_blank"]);
							}
						} else {
							const onebox = cachedInlineOnebox(href);
							if (onebox && onebox.title) {
								text.content = onebox.title;
								child.attrJoin("class", "inline-onebox");
								if (onebox.css_class) child.attrJoin("class", onebox.css_class);
							} else if (!onebox) child.attrJoin("class", "inline-onebox-loading");
						}
					}
				}
			}
		}
	}
	function setup$5(helper) {
		helper.registerOptions((opts, siteSettings, state) => {
			opts.maxOneboxes = state.oneboxLimit === NO_ONEBOX_LIMIT ? Infinity : siteSettings.max_oneboxes_per_post;
		});
		helper.registerPlugin((md) => {
			md.core.ruler.after("linkify", "onebox", applyOnebox);
		});
	}

// ../discourse-markdown-it/src/features/paragraph.js
	var paragraph_exports = /* @__PURE__ */ __exportAll$1({ setup: () => setup$4 });
	function paragraph(state, startLine) {
		let content, terminate, i, l, token, oldParentType, nextLine = startLine + 1, terminatorRules = state.md.block.ruler.getRules("paragraph"), endLine = state.lineMax, hasLeadingSpace = false;
		oldParentType = state.parentType;
		state.parentType = "paragraph";
		for (; nextLine < endLine && !state.isEmpty(nextLine); nextLine++) {
			if (state.sCount[nextLine] - state.blkIndent > 3) continue;
			if (state.sCount[nextLine] < 0) continue;
			terminate = false;
			for (i = 0, l = terminatorRules.length; i < l; i++) if (terminatorRules[i](state, nextLine, endLine, true)) {
				terminate = true;
				break;
			}
			if (terminate) break;
		}
		content = state.getLines(startLine, nextLine, state.blkIndent, false);
		i = 0;
		let contentLength = content.length;
		while (i < contentLength) {
			let chr = content.charCodeAt(i);
			if (chr === 10) hasLeadingSpace = false;
			else if (state.md.utils.isWhiteSpace(chr)) hasLeadingSpace = true;
			else break;
			i++;
		}
		content = content.trim();
		state.line = nextLine;
		token = state.push("paragraph_open", "p", 1);
		token.map = [startLine, state.line];
		token.leading_space = hasLeadingSpace;
		token = state.push("inline", "", 0);
		token.content = content;
		token.map = [startLine, state.line];
		token.children = [];
		token.leading_space = hasLeadingSpace;
		state.push("paragraph_close", "p", -1);
		state.parentType = oldParentType;
		return true;
	}
	function setup$4(helper) {
		helper.registerPlugin((md) => {
			md.block.ruler.at("paragraph", paragraph);
		});
	}

// ../discourse-markdown-it/src/features/quotes.js
	var quotes_exports = /* @__PURE__ */ __exportAll$1({
		AI_QUOTE_MARKER: () => AI_QUOTE_MARKER,
		setup: () => setup$3
	});
	const AI_QUOTE_MARKER = "[!AI]";
	function markAiBlockquote(state, line, _endLine, silent) {
		const quote = state.tokens.at(-1);
		if (silent || quote?.type !== "blockquote_open" || quote.map[0] !== line || state.sCount[line] - state.blkIndent >= 4) return false;
		const start = state.bMarks[line] + state.tShift[line];
		if (state.src.slice(start, state.eMarks[line]).trimEnd() !== "[!AI]") return false;
		quote.attrSet("data-ai-generated", "true");
		state.line = line + 1;
		return true;
	}
	const rule$1 = {
		tag: "quote",
		before(state, tagInfo) {
			const attrs = tagInfo.attrs;
			let options = state.md.options.discourse;
			let quoteInfo = attrs["_default"];
			let username, postNumber, topicId, avatarImg, primaryGroupName, full, displayName;
			if (quoteInfo) {
				let split = quoteInfo.split(/\,\s*/);
				username = split[0];
				let i = 1;
				for (; i < split.length; i++) {
					if (split[i].startsWith("post:")) {
						postNumber = parseInt(split[i].slice(5), 10);
						continue;
					}
					if (split[i].startsWith("topic:")) {
						topicId = parseInt(split[i].slice(6), 10);
						continue;
					}
					if (/full:\s*true/.test(split[i])) {
						full = true;
						continue;
					}
					if (split[i].startsWith("username:")) {
						displayName = split.slice(0, split.indexOf(`post:${postNumber}`)).join(", ");
						username = split[i].slice(9);
						continue;
					}
				}
			}
			if (options.lookupAvatarByPostNumber) avatarImg = options.lookupAvatarByPostNumber(postNumber, topicId);
			else if (options.lookupAvatar) avatarImg = options.lookupAvatar(username);
			if (options.lookupPrimaryUserGroupByPostNumber) primaryGroupName = options.lookupPrimaryUserGroupByPostNumber(postNumber, topicId);
			else if (options.lookupPrimaryUserGroup) primaryGroupName = options.lookupPrimaryUserGroup(username);
			if (options.formatUsername) displayName = displayName || options.formatUsername(username);
			else displayName = displayName || username;
			let token = state.push("bbcode_open", "aside", 1);
			token.attrs = [];
			if (primaryGroupName && primaryGroupName.length !== 0) token.attrs.push(["class", `quote group-${primaryGroupName}`]);
			else token.attrs.push(["class", "quote no-group"]);
			if (username) token.attrs.push(["data-username", username]);
			if (displayName && displayName !== username) token.attrs.push(["data-display-name", displayName]);
			if (postNumber) token.attrs.push(["data-post", postNumber]);
			if (topicId) token.attrs.push(["data-topic", topicId]);
			if (full) token.attrs.push(["data-full", "true"]);
			if (username) {
				let forOtherTopic = options.topicId && topicId !== options.topicId;
				let offTopicQuote = postNumber && options.getTopicInfo && (forOtherTopic || options.forceQuoteLink);
				token = state.push("quote_header_open", "div", 1);
				token.attrs = [["class", "title"]];
				token = state.push("quote_controls_open", "div", 1);
				token.attrs = [["class", "quote-controls"]];
				state.push("quote_controls_close", "div", -1);
				if (avatarImg) {
					token = state.push("html_inline", "", 0);
					token.content = avatarImg;
				}
				if (offTopicQuote) {
					const topicInfo = options.getTopicInfo(topicId);
					if (topicInfo) {
						let href = topicInfo.href;
						if (postNumber > 0) href += "/" + postNumber;
						let title = topicInfo.title;
						if (options.enableEmoji) title = performEmojiUnescape(topicInfo.title, {
							getURL: options.getURL,
							emojiSet: options.emojiSet,
							emojiCDNUrl: options.emojiCDNUrl,
							enableEmojiShortcuts: options.enableEmojiShortcuts,
							inlineEmoji: options.inlineEmoji,
							lazy: true
						});
						token = state.push("link_open", "a", 1);
						token.attrs = [["href", href]];
						token.block = false;
						token = state.push("html_inline", "", 0);
						token.content = title;
						token = state.push("link_close", "a", -1);
						token.block = false;
					}
				} else {
					token = state.push("text", "", 0);
					token.content = ` ${displayName}:`;
				}
				state.push("quote_header_close", "div", -1);
			}
			token = state.push("bbcode_open", "blockquote", 1);
			if (attrs.ai === "") {
				token.attrs = [["data-ai-generated", "true"]];
				token = state.push("html_inline", "", 0);
				token.content = renderAiBadge(state.md);
			}
		},
		after(state) {
			state.push("bbcode_close", "blockquote", -1);
			state.push("bbcode_close", "aside", -1);
		}
	};
	function setup$3(helper) {
		helper.registerOptions((opts, siteSettings) => {
			opts.enableEmoji = siteSettings.enable_emoji;
			opts.emojiSet = siteSettings.emoji_set;
			opts.emojiCDNUrl = siteSettings.external_emoji_url;
			opts.enableEmojiShortcuts = siteSettings.enable_emoji_shortcuts;
			opts.inlineEmoji = siteSettings.enable_inline_emoji_translation;
		});
		helper.registerPlugin((md) => {
			md.block.bbcode.ruler.push("quotes", rule$1);
			md.block.ruler.before("heading", "ai_blockquote", markAiBlockquote);
			const renderOpen = md.renderer.rules.blockquote_open;
			md.renderer.rules.blockquote_open = (tokens, idx, options, env, slf) => {
				const open = renderOpen ? renderOpen(tokens, idx, options, env, slf) : slf.renderToken(tokens, idx, options);
				return tokens[idx].attrGet("data-ai-generated") === "true" ? open + renderAiBadge(md) : open;
			};
		});
		helper.allowList([
			"img[class=avatar]",
			"img[loading=lazy]",
			"blockquote[data-ai-generated=true]",
			...aiBadgeAllowList
		]);
		helper.allowList({ custom(tag, name, value) {
			if (tag === "aside" && name === "class") return value === "quote no-group" || /^quote group-[^\s&]+$/.test(value);
		} });
	}

// ../discourse-markdown-it/src/features/table.js
	var table_exports = /* @__PURE__ */ __exportAll$1({ setup: () => setup$2 });
	const PIPE_PLACEHOLDER = "\0";
	function linkEndWithPipe(inlineState, start, isImage) {
		const { md, src } = inlineState;
		const inlineEnd = inlineState.pos;
		const labelMarker = start + (isImage ? 1 : 0);
		const labelEnd = md.helpers.parseLinkLabel(inlineState, labelMarker, !isImage);
		if (labelEnd < 0) return;
		const destinationMarker = labelEnd + 1;
		let end;
		if (src[destinationMarker] === "(" && inlineEnd > destinationMarker + 1) end = inlineEnd;
		else if (src[destinationMarker] === "[") {
			const referenceEnd = md.helpers.parseLinkLabel(inlineState, destinationMarker);
			if (referenceEnd >= 0) end = referenceEnd + 1;
		}
		return end && src.slice(start, end).includes("|") ? end : void 0;
	}
	function protectLinePipes(md, env, line) {
		if (!line.includes("|") || !line.includes("[")) return line;
		const inlineState = new md.inline.State(line, md, env, []);
		let output = "";
		let copiedUntil = 0;
		while (inlineState.pos < line.length) {
			const start = inlineState.pos;
			const isImage = line.startsWith("![", start);
			md.inline.skipToken(inlineState);
			if (!isImage && line[start] !== "[") continue;
			const end = linkEndWithPipe(inlineState, start, isImage);
			if (end !== void 0) {
				output += line.slice(copiedUntil, start);
				output += line.slice(start, end).replaceAll("|", PIPE_PLACEHOLDER);
				copiedUntil = end;
				inlineState.pos = end;
			}
		}
		return copiedUntil ? output + line.slice(copiedUntil) : line;
	}
	function protectLinkPipes(state) {
		if (!state.src.includes("|") || !state.src.includes("[")) return;
		state.src = state.src.split("\n").map((line) => protectLinePipes(state.md, state.env, line)).join("\n");
	}
	function restoreLinkPipes(state) {
		if (!state.src.includes(PIPE_PLACEHOLDER)) return;
		for (const token of state.tokens) {
			if (token.content?.includes(PIPE_PLACEHOLDER)) token.content = token.content.replaceAll(PIPE_PLACEHOLDER, "|");
			if (token.info?.includes(PIPE_PLACEHOLDER)) token.info = token.info.replaceAll(PIPE_PLACEHOLDER, "|");
		}
		state.src = state.src.replaceAll(PIPE_PLACEHOLDER, "|");
	}
	function setup$2(helper) {
		helper.registerPlugin((md) => {
			md.core.ruler.after("normalize", "protect_link_pipes", protectLinkPipes);
			md.core.ruler.after("block", "restore_link_pipes", restoreLinkPipes);
			md.renderer.rules.table_open = function() {
				return "<div class=\"md-table\">\n<table>\n";
			};
			md.renderer.rules.table_close = function() {
				return "</table>\n</div>";
			};
		});
		helper.allowList({ custom(tag, attr, val) {
			if (tag !== "th" && tag !== "td") return false;
			if (attr !== "style") return false;
			return val === "text-align:right" || val === "text-align:left" || val === "text-align:center";
		} });
		helper.allowList([
			"table",
			"tbody",
			"thead",
			"tr",
			"th",
			"th[colspan]",
			"th[rowspan]",
			"td",
			"td[colspan]",
			"td[rowspan]",
			"div.md-table"
		]);
	}

// ../discourse-markdown-it/src/features/upload-protocol.js
	var upload_protocol_exports = /* @__PURE__ */ __exportAll$1({ setup: () => setup$1 });
	const HTML_TYPES = ["html_block", "html_inline"];
	function addImage(uploads, token) {
		if (token.attrs) for (let i = 0; i < token.attrs.length; i++) {
			const value = token.attrs[i][1];
			if (value?.startsWith("upload://")) {
				uploads.push({
					token,
					srcIndex: i,
					origSrc: value
				});
				break;
			}
		}
	}
	function attr(name, value) {
		if (value) return `${name}="${import_lib.default.escapeAttrValue(value)}"`;
		return name;
	}
	function uploadLocatorString(url) {
		return `___REPLACE_UPLOAD_SRC_${url}___`;
	}
	function findUploadsInHtml(uploads, blockToken) {
		let foundImage = false;
		let allowList;
		const filter = new import_lib.FilterXSS({
			allowList: [],
			allowCommentTag: true,
			onTag(tag, html, info) {
				info.isWhite = true;
				allowList[tag] = [];
			},
			onTagAttr(tag, name, value) {
				if (tag === "img" && name === "src" && value.startsWith("upload://")) {
					uploads.push({
						token: blockToken,
						srcIndex: null,
						origSrc: value
					});
					foundImage = true;
					return uploadLocatorString(value);
				}
				return attr(name, value);
			}
		});
		allowList = filter.options.whiteList;
		const newContent = filter.process(blockToken.content);
		if (foundImage) blockToken.content = newContent;
	}
	function processToken(uploads, token) {
		if (token.tag === "img" || token.tag === "a") addImage(uploads, token);
		else if (HTML_TYPES.includes(token.type)) findUploadsInHtml(uploads, token);
		if (token.children) for (let j = 0; j < token.children.length; j++) {
			const childToken = token.children[j];
			processToken(uploads, childToken);
		}
	}
	function rule(state) {
		let uploads = [];
		for (let i = 0; i < state.tokens.length; i++) {
			let blockToken = state.tokens[i];
			processToken(uploads, blockToken);
		}
		if (uploads.length > 0) {
			let srcList = uploads.map((u) => u.origSrc);
			let lookup = state.md.options.discourse.lookupUploadUrls;
			let longUrls = lookup && lookup(srcList) || {};
			uploads.forEach(({ token, srcIndex, origSrc }) => {
				let mapped = longUrls[origSrc];
				if (HTML_TYPES.includes(token.type)) {
					const locator = uploadLocatorString(origSrc);
					let attrs = [];
					if (mapped) attrs.push(attr("src", mapped.url), attr("data-base62-sha1", mapped.base62_sha1));
					else attrs.push(attr("src", state.md.options.discourse.getURL("/images/transparent.png")), attr("data-orig-src", origSrc));
					token.content = token.content.replace(locator, () => attrs.join(" "));
				} else if (token.tag === "img") {
					if (mapped) {
						token.attrs[srcIndex][1] = mapped.url;
						token.attrs.push(["data-base62-sha1", mapped.base62_sha1]);
					} else {
						if (token.content.match(/\|video|\|audio/)) token.attrs[srcIndex][1] = state.md.options.discourse.getURL("/404");
						else token.attrs[srcIndex][1] = state.md.options.discourse.getURL("/images/transparent.png");
						token.attrs.push(["data-orig-src", origSrc]);
					}
				} else if (token.tag === "a") {
					if (mapped) {
						if (state.md.options.discourse.limitedSiteSettings.secureUploads && (mapped.url.includes("secure-media-uploads") || mapped.url.includes("secure-uploads"))) token.attrs[srcIndex][1] = mapped.url;
						else token.attrs[srcIndex][1] = mapped.short_path;
					} else {
						token.attrs[srcIndex][1] = state.md.options.discourse.getURL("/404");
						token.attrs.push(["data-orig-href", origSrc]);
					}
				}
			});
		}
	}
	function setup$1(helper) {
		if (helper.getOptions().previewing) helper.allowList(["img.resizable"]);
		helper.allowList([
			"img[data-orig-src]",
			"img[data-base62-sha1]",
			"a[data-orig-href]"
		]);
		helper.registerPlugin((md) => {
			md.core.ruler.push("upload-protocol", rule);
		});
	}

// ../discourse-markdown-it/src/features/watched-words.js
	var watched_words_exports = /* @__PURE__ */ __exportAll$1({
		priority: () => 1,
		setup: () => setup
	});
	const MAX_MATCHES = 100;
	function isLinkOpen(str) {
		return /^<a[>\s]/i.test(str);
	}
	function isLinkClose(str) {
		return /^<\/a\s*>/i.test(str);
	}
	function findAllMatches(text, matchers) {
		const matches = [];
		for (const { word, pattern, replacement, link, html } of matchers) {
			if (matches.length >= MAX_MATCHES) break;
			if (word.test(text)) for (const match of text.matchAll(pattern)) {
				matches.push({
					index: match.index + match[0].indexOf(match[1]),
					text: match[1],
					replacement,
					link,
					html
				});
				if (matches.length >= MAX_MATCHES) break;
			}
		}
		return matches.sort((a, b) => a.index - b.index);
	}
	const priority = 1;
	const NONE = 0;
	const MENTION = 1;
	const HASHTAG_LINK = 2;
	const HASHTAG_SPAN = 3;
	const HASHTAG_ICON_SPAN = 4;
	function setup(helper) {
		const opts = helper.getOptions();
		helper.registerPlugin((md) => {
			const matchers = [];
			if (md.options.discourse.watchedWordsReplace) Object.entries(md.options.discourse.watchedWordsReplace).forEach(([regexpString, options]) => {
				matchers.push({
					word: new RegExp(options.regexp, options.case_sensitive ? "" : "i"),
					pattern: new RegExp(regexpString, options.case_sensitive ? "gu" : "gui"),
					replacement: options.replacement,
					link: false,
					html: options.html
				});
			});
			if (md.options.discourse.watchedWordsLink) Object.entries(md.options.discourse.watchedWordsLink).forEach(([regexpString, options]) => {
				matchers.push({
					word: new RegExp(options.regexp, options.case_sensitive ? "" : "i"),
					pattern: new RegExp(regexpString, options.case_sensitive ? "gu" : "gui"),
					replacement: options.replacement,
					link: true
				});
			});
			if (matchers.length === 0) return;
			const cache = /* @__PURE__ */ new Map();
			md.core.ruler.push("watched-words", (state) => {
				for (let j = 0, l = state.tokens.length; j < l; j++) {
					if (state.tokens[j].type !== "inline") continue;
					let tokens = state.tokens[j].children;
					let htmlLinkLevel = 0;
					let lastType = NONE;
					let currentType = NONE;
					for (let i = 0; i < tokens.length; ++i) {
						const currentToken = tokens[i];
						if (currentToken.type === "mention_open") lastType = MENTION;
						else if ((currentToken.type === "link_open" || currentToken.type === "span_open") && currentToken.attrs && currentToken.attrs.some((attr) => attr[0] === "class" && (attr[1] === "hashtag" || attr[1] === "hashtag-cooked" || attr[1] === "hashtag-raw"))) lastType = currentToken.type === "link_open" ? HASHTAG_LINK : HASHTAG_SPAN;
						if (currentToken.type === "span_open" && currentToken.attrs && currentToken.attrs.some((attr) => attr[0] === "class" && attr[1] === "hashtag-icon-placeholder")) currentType = HASHTAG_ICON_SPAN;
						if (lastType !== NONE) currentToken.skipReplace = true;
						if (lastType === MENTION && currentToken.type === "mention_close" || lastType === HASHTAG_LINK && currentToken.type === "link_close" || lastType === HASHTAG_SPAN && currentToken.type === "span_close" && currentType !== HASHTAG_ICON_SPAN) lastType = NONE;
					}
					for (let i = tokens.length - 1; i >= 0; i--) {
						const currentToken = tokens[i];
						if (currentToken.type === "link_close") {
							i--;
							while (tokens[i].level !== currentToken.level && tokens[i].type !== "link_open") i--;
							continue;
						}
						if (currentToken.type === "html_inline") {
							if (isLinkOpen(currentToken.content) && htmlLinkLevel > 0) htmlLinkLevel--;
							if (isLinkClose(currentToken.content)) htmlLinkLevel++;
						}
						if (currentToken.skipReplace) continue;
						if (currentToken.type === "text") {
							const text = currentToken.content;
							let matches;
							if (cache.has(text)) matches = cache.get(text);
							else {
								matches = findAllMatches(text, matchers);
								cache.set(text, matches);
							}
							const nodes = [];
							let level = currentToken.level;
							let lastPos = 0;
							let token;
							for (let ln = 0; ln < matches.length; ln++) {
								if (matches[ln].index < lastPos) continue;
								if (matches[ln].index > lastPos) {
									token = new state.Token("text", "", 0);
									token.content = text.slice(lastPos, matches[ln].index);
									token.level = level;
									nodes.push(token);
								}
								if (matches[ln].link) {
									const url = state.md.normalizeLink(matches[ln].replacement);
									if (htmlLinkLevel === 0 && state.md.validateLink(url)) {
										token = new state.Token("link_open", "a", 1);
										token.attrs = [["href", url]];
										if (opts.discourse.previewing) token.attrs.push(["data-word", ""]);
										token.level = level++;
										token.markup = "linkify";
										token.info = "auto";
										nodes.push(token);
										token = new state.Token("text", "", 0);
										token.content = matches[ln].text;
										token.level = level;
										nodes.push(token);
										token = new state.Token("link_close", "a", -1);
										token.level = --level;
										token.markup = "linkify";
										token.info = "auto";
										nodes.push(token);
									}
								} else {
									let tokenType = matches[ln].html ? "html_inline" : "text";
									token = new state.Token(tokenType, "", 0);
									token.content = matches[ln].replacement;
									token.level = level;
									nodes.push(token);
								}
								lastPos = matches[ln].index + matches[ln].text.length;
							}
							if (lastPos < text.length) {
								token = new state.Token("text", "", 0);
								token.content = text.slice(lastPos);
								token.level = level;
								nodes.push(token);
							}
							state.tokens[j].children = tokens = md.utils.arrayReplaceAt(tokens, i, nodes);
						}
					}
				}
			});
		});
	}

// ../discourse-markdown-it/src/features/index.js
	var features_exports = /* @__PURE__ */ __exportAll$1({ default: () => features_default });
	var features_default = [
		feature("watched-words", watched_words_exports),
		feature("upload-protocol", upload_protocol_exports),
		feature("text-post-process", text_post_process_exports),
		feature("table", table_exports),
		feature("quotes", quotes_exports),
		feature("paragraph", paragraph_exports),
		feature("onebox", onebox_exports),
		feature("newline", newline_exports),
		feature("mentions", mentions_exports),
		feature("image-grid", image_grid_exports),
		feature("image-controls", image_controls_exports),
		feature("html-img", html_img_exports),
		feature("hashtag-autocomplete", hashtag_autocomplete_exports),
		feature("emoji", emoji_exports),
		feature("d-wrap", d_wrap_exports),
		feature("custom-typographer-replacements", custom_typographer_replacements_exports),
		feature("code", code_exports),
		feature("censored", censored_exports),
		feature("bbcode-inline", bbcode_inline_exports),
		feature("bbcode-block", bbcode_block_exports),
		feature("anchor", anchor_exports)
	];
	function feature(id, { setup, priority = 0 }) {
		return {
			id,
			setup,
			priority
		};
	}

// ../discourse-markdown-it/src/options.js
	var options_exports = /* @__PURE__ */ __exportAll$1({ default: () => buildOptions });
	function buildOptions(state) {
		const { siteSettings, getURL, lookupAvatar, lookupPrimaryUserGroup, getTopicInfo, topicId, postId, forceQuoteLink, userId, hashtagUserIds, getCurrentUser, currentUser, lookupAvatarByPostNumber, lookupPrimaryUserGroupByPostNumber, formatUsername, emojiUnicodeReplacer, lookupUploadUrls, previewing, censoredRegexp, disableEmojis, customEmojiTranslation, watchedWordsReplace, watchedWordsLink, emojiDenyList, featuresOverride, markdownItRules, additionalOptions, hashtagTypesInPriorityOrder, hashtagIcons, hashtagLookup, hashtagLookupLimit, allowedIframes } = state;
		let features = {};
		if (state.features) features = deepMerge(features, state.features);
		return {
			options: {
				sanitize: true,
				getURL,
				features,
				lookupAvatar,
				lookupPrimaryUserGroup,
				getTopicInfo,
				topicId,
				postId,
				forceQuoteLink,
				userId,
				hashtagUserIds,
				getCurrentUser,
				currentUser,
				lookupAvatarByPostNumber,
				lookupPrimaryUserGroupByPostNumber,
				formatUsername,
				unicodeUsernames: siteSettings.unicode_usernames,
				emojiUnicodeReplacer,
				lookupUploadUrls,
				censoredRegexp,
				customEmojiTranslation,
				allowedHrefSchemes: siteSettings.allowed_href_schemes ? siteSettings.allowed_href_schemes.split("|") : null,
				allowedIframes: (allowedIframes ?? siteSettings.allowed_iframes?.split("|") ?? []).filter((str) => (str.match(/\//g) || []).length >= 3),
				markdownIt: true,
				previewing,
				disableEmojis,
				watchedWordsReplace,
				watchedWordsLink,
				emojiDenyList,
				featuresOverride,
				markdownItRules,
				additionalOptions,
				hashtagTypesInPriorityOrder,
				hashtagIcons,
				hashtagLookup,
				hashtagLookupLimit
			},
			siteSettings,
			state
		};
	}

// ../discourse/pretty-text/text-replace.ts
	var text_replace_exports = /* @__PURE__ */ __exportAll$1({ textReplace: () => textReplace });
	/**
	* Replaces the text tokens of every inline block with the tokens a callback
	* returns.
	*
	* @param state - The state of a markdown-it core rule.
	* @param callback - Called with the content of each text token that isn't
	*   skipped. It returns the tokens that replace it, or a falsy value to keep it.
	* @param skipAllLinks - Whether to skip the text inside every link. When
	*   false, only the text inside autolinks is skipped.
	*/
	function textReplace(state, callback, skipAllLinks) {
		const blockTokens = state.tokens;
		let i, j, l, tokens, token, linkLevel = 0;
		for (j = 0, l = blockTokens.length; j < l; j++) {
			if (blockTokens[j].type !== "inline") continue;
			tokens = blockTokens[j].children;
			for (i = tokens.length - 1; i >= 0; i--) {
				token = tokens[i];
				if (skipAllLinks) {
					if (token.type === "link_open" || token.type === "link_close") linkLevel -= token.nesting;
					else if (token.type === "html_inline") {
						if (token.content.slice(0, 2).toLowerCase() === "<a") {
							if (token.content.match(/^<a(\s.*)?>/i)) linkLevel++;
						} else if (token.content.slice(0, 4).toLowerCase() === "</a>") linkLevel--;
					}
				} else if (token.type === "link_open" || token.type === "link_close") {
					if (token.info === "auto") linkLevel -= token.nesting;
				}
				if (token.type === "text" && linkLevel === 0) {
					let split;
					if (split = callback(token.content, state)) blockTokens[j].children = tokens = state.md.utils.arrayReplaceAt(tokens, i, split);
				}
			}
		}
	}

// ../discourse-markdown-it/src/setup.js
	var setup_exports = /* @__PURE__ */ __exportAll$1({ default: () => setupIt });
	function setupIt(features, options, siteSettings, state) {
		Setup.run(features, options, siteSettings, state);
	}
	var Setup = class Setup {
		static run(features, options, siteSettings, state) {
			if (options.setup) return;
			const setup = new Setup(options);
			features.sort((a, b) => a.priority - b.priority);
			for (const feature of features) setup.#setupFeature(feature.id, feature.setup);
			for (const entry of Object.entries(state.allowListed ?? {})) setup.allowList(entry);
			setup.#runOptionsCallbacks(siteSettings, state);
			setup.#enableMarkdownFeatures();
			setup.#finalizeGetOptions(siteSettings);
			setup.#makeEngine();
			setup.#buildCookFunctions();
		}
		#context;
		#options;
		#allowListed = [];
		#customMarkdownCookFunctionCallbacks = [];
		#loadedFeatures = [];
		#optionCallbacks = [];
		#pluginCallbacks = [];
		constructor(options) {
			options.markdownIt = true;
			this.#options = options;
			this.#context = { options };
		}
		allowList(entry) {
			this.#allowListed.push(entry);
		}
		registerOptions(entry) {
			this.#optionCallbacks.push(entry);
		}
		registerPlugin(entry) {
			this.#pluginCallbacks.push(entry);
		}
		buildCookFunction(entry) {
			this.#customMarkdownCookFunctionCallbacks.push(entry);
		}
		#setupFeature(featureName, callback) {
			let loaned = this;
			const doSetup = (methodName, ...args) => {
				if (loaned === null) throw new Error(`${featureName}: ${methodName} can only be called during setup()!`);
				if (loaned[methodName]) return loaned[methodName](...args);
			};
			callback(new API(featureName, this.#context, doSetup));
			this.#loadedFeatures.push(featureName);
			loaned = null;
		}
		#runOptionsCallbacks(siteSettings, state) {
			this.#drain(this.#optionCallbacks, ([, callback]) => callback(this.#options, siteSettings, state));
		}
		#enableMarkdownFeatures({ features, featuresOverride } = this.#options) {
			const allFeatures = /* @__PURE__ */ new Set([...this.#drain(this.#loadedFeatures), ...Object.keys(features)]);
			if (featuresOverride) for (const feature of allFeatures) features[feature] = featuresOverride.includes(feature);
			else for (let feature of allFeatures) features[feature] ??= true;
		}
		#finalizeGetOptions(siteSettings) {
			const options = this.#options;
			const discourse = {};
			for (const [key, value] of Object.entries(options)) {
				discourse[key] = value;
				delete options[key];
			}
			discourse.helpers = { textReplace };
			discourse.limitedSiteSettings = {
				secureUploads: siteSettings.secure_uploads,
				traditionalMarkdownLinebreaks: siteSettings.traditional_markdown_linebreaks,
				enableMarkdownLinkify: siteSettings.enable_markdown_linkify,
				enableMarkdownTypographer: siteSettings.enable_markdown_typographer,
				markdownTypographerQuotationMarks: siteSettings.markdown_typographer_quotation_marks,
				markdownLinkifyTlds: siteSettings.markdown_linkify_tlds
			};
			this.#context.options = options.discourse = discourse;
		}
		#makeEngine() {
			const options = this.#options;
			const { discourse } = options;
			const { markdownItRules, limitedSiteSettings } = discourse;
			const { enableMarkdownLinkify, enableMarkdownTypographer, traditionalMarkdownLinebreaks } = limitedSiteSettings;
			options.allowListed = this.#drain(this.#allowListed);
			options.pluginCallbacks = this.#drain(this.#pluginCallbacks);
			makeEngine(options, {
				discourse,
				html: true,
				breaks: !traditionalMarkdownLinebreaks,
				xhtmlOut: false,
				linkify: enableMarkdownLinkify,
				typographer: enableMarkdownTypographer
			}, markdownItRules);
		}
		#buildCookFunctions() {
			const options = this.#options;
			let callbackArg = (engineOptions, afterBuild) => afterBuild(this.#buildCookFunction(engineOptions, options));
			this.#drain(this.#customMarkdownCookFunctionCallbacks, ([, callback]) => {
				callback(options, callbackArg);
			});
		}
		#buildCookFunction(engineOptions, defaultOptions) {
			const options = {};
			options.allowListed = defaultOptions.allowListed;
			options.pluginCallbacks = defaultOptions.pluginCallbacks;
			options.sanitizer = defaultOptions.sanitizer;
			const features = cloneJSON(defaultOptions.discourse.features);
			options.discourse = {
				...defaultOptions.discourse,
				features
			};
			this.#enableMarkdownFeatures({
				features,
				featuresOverride: engineOptions.featuresOverride
			});
			const markdownItOptions = {
				discourse: options.discourse,
				html: defaultOptions.engine.options.html,
				breaks: defaultOptions.engine.options.breaks,
				xhtmlOut: defaultOptions.engine.options.xhtmlOut,
				linkify: defaultOptions.engine.options.linkify,
				typographer: defaultOptions.engine.options.typographer
			};
			const { lazy, markdownItRules } = engineOptions;
			if (!lazy) makeEngine(options, markdownItOptions, markdownItRules);
			return function customCookFunction(raw) {
				if (!options.setup) makeEngine(options, markdownItOptions, markdownItRules);
				return cook(raw, options);
			};
		}
		#drain(items, callback) {
			if (callback) {
				let item = items.shift();
				while (item) {
					callback(item);
					item = items.shift();
				}
			} else {
				const cloned = [...items];
				items.length = 0;
				return cloned;
			}
		}
	};
	var API = class {
		#name;
		#context;
		#setup;
		#deprecate;
		constructor(featureName, context, setup) {
			this.#name = featureName;
			this.#context = context;
			this.#setup = setup;
			this.#deprecate = (methodName, ...args) => {
				if (window.console && window.console.log) window.console.log(featureName + ": " + methodName + " is deprecated, please use the new markdown it APIs");
				return setup(methodName, ...args);
			};
		}
		get markdownIt() {
			return true;
		}
		getOptions() {
			return this.#context.options;
		}
		allowList(info) {
			this.#setup("allowList", [this.#name, info]);
		}
		registerOptions(callback) {
			this.#setup("registerOptions", [this.#name, callback]);
		}
		registerPlugin(callback) {
			this.#setup("registerPlugin", [this.#name, callback]);
		}
		buildCookFunction(callback) {
			this.#setup("buildCookFunction", [this.#name, callback]);
		}
		registerInline() {
			this.#deprecate("registerInline");
		}
		replaceBlock() {
			this.#deprecate("replaceBlock");
		}
		addPreProcessor() {
			this.#deprecate("addPreProcessor");
		}
		inlineReplace() {
			this.#deprecate("inlineReplace");
		}
		postProcessTag() {
			this.#deprecate("postProcessTag");
		}
		inlineRegexp() {
			this.#deprecate("inlineRegexp");
		}
		inlineBetween() {
			this.#deprecate("inlineBetween");
		}
		postProcessText() {
			this.#deprecate("postProcessText");
		}
		onParseNode() {
			this.#deprecate("onParseNode");
		}
		registerBlock() {
			this.#deprecate("registerBlock");
		}
	};

// ../discourse-markdown-it/src/index.js
	var src_exports = /* @__PURE__ */ __exportAll$1({ default: () => DiscourseMarkdownIt });
	function NOOP(ident) {
		return ident;
	}
	var DiscourseMarkdownIt = class DiscourseMarkdownIt {
		static withDefaultFeatures() {
			return this.withFeatures(features_default);
		}
		static withCustomFeatures(features, omitFromDefault) {
			const omitIds = new Set(omitFromDefault);
			return this.withFeatures([...features_default.filter((f) => !omitIds.has(f.id)), ...features]);
		}
		static withFeatures(features) {
			const withOptions = (options) => this.withOptions(features, options);
			return { withOptions };
		}
		static withOptions(features, rawOptions) {
			const { options, siteSettings, state } = buildOptions(rawOptions);
			setupIt(features, options, siteSettings, state);
			return new DiscourseMarkdownIt(options);
		}
		static minimal() {
			return this.withFeatures([]).withOptions({ siteSettings: {} });
		}
		constructor(options) {
			if (!options.setup) throw new Error("Cannot construct DiscourseMarkdownIt from raw options, use DiscourseMarkdownIt.withOptions() instead");
			this.options = options;
		}
		get allowLister() {
			return this.options.allowLister;
		}
		get linkify() {
			return this.options.engine.linkify;
		}
		/**
		* Replaces the sanitizer with a pass-through, so `cook` renders whatever HTML
		* it is given. Only for trusted input: it drops the allow-lister, and with it
		* the normalization that lets `unhoistForCooked` tell a tag from text.
		*/
		disableSanitizer() {
			this.options.sanitizer = this.options.discourse.sanitizer = NOOP;
		}
		cook(raw) {
			if (raw === void 0 || raw === null) return "";
			raw = raw.toString();
			if (!raw || raw.length === 0) return "";
			let result;
			result = cook(raw, this.options);
			return result ? result : "";
		}
		parse(markdown, env = {}) {
			return this.options.engine.parse(markdown, env);
		}
		sanitize(html) {
			return this.options.sanitizer(html).trim();
		}
	};

// pretty-text-ruby-interface.js
	const ruby = globalThis.__Ruby;
	function getURLNoCDN(url) {
		const paths = runtime.paths;
		if (!url) return url;
		if (url !== "/" && !/^\/[^\/]/.test(url)) return url;
		if (url.startsWith(`${paths.baseUri}/`) || url === paths.baseUri) return url;
		if (url[0] !== "/") url = "/" + url;
		return paths.baseUri + url;
	}
	function getURL(url) {
		const paths = runtime.paths;
		url = getURLNoCDN(url);
		if (paths.CDN && /^\\\/[^\\\/]/.test(url)) url = paths.CDN + url;
		else if (paths.S3CDN) url = url.replace(paths.S3BaseUrl, paths.S3CDN);
		return url;
	}
	const lookupUploadUrls = (urls) => ruby.lookup_upload_urls(urls);
	const getTopicInfo = (i) => ruby.get_topic_info(i);
	const hashtagLookup = (slug, cookingUserId, typesInPriorityOrder) => ruby.hashtag_lookup(slug, cookingUserId, typesInPriorityOrder);
	const lookupAvatar = (p) => avatarImg({
		size: "tiny",
		avatarTemplate: ruby.avatar_template(p)
	}, getURL);
	const formatUsername = (username) => ruby.format_username(username);
	const lookupPrimaryUserGroup = (username) => ruby.lookup_primary_user_group(username);
	const getCurrentUser = (userId) => ruby.get_current_user(userId);
	let emojiUnicodeReplacer = null;
	function buildEmojiUnicodeReplacer(replacements) {
		const regexp = new RegExp(emojiReplacementRegex, "g");
		return function(text) {
			return text.replace(regexp, (match, index) => {
				const replacement = replacements[match] || replacements[match.replace(/\uFE0F$/, "")];
				if (!replacement) return match;
				return `${/\B/.test(text.charAt(index - 1)) ? "" : "​"}:${replacement}:`;
			}).replace(/\uFE0F/g, "");
		};
	}
	var PrettyTextRubyInterface = class {
		static cook(text, optInput) {
			runtime.paths = optInput.paths || {};
			runtime.avatarSizes = optInput.avatar_sizes;
			optInput.getURL = getURL;
			optInput.getCurrentUser = getCurrentUser;
			optInput.lookupAvatar = lookupAvatar;
			optInput.lookupPrimaryUserGroup = lookupPrimaryUserGroup;
			optInput.formatUsername = formatUsername;
			optInput.getTopicInfo = getTopicInfo;
			optInput.hashtagLookup = hashtagLookup;
			optInput.lookupUploadUrls = lookupUploadUrls;
			optInput.emojiUnicodeReplacer = emojiUnicodeReplacer;
			const pt = DiscourseMarkdownIt.withCustomFeatures(loadPluginFeatures()).withOptions(optInput);
			if (optInput.disableSanitizer) pt.disableSanitizer();
			return pt.cook(text);
		}
		static sanitize(html, allowListOptions) {
			return sanitize(html, new AllowLister(allowListOptions));
		}
		static avatarImg(avatarTemplate, size, paths, avatarSizes) {
			runtime.paths = paths || {};
			runtime.avatarSizes = avatarSizes;
			return avatarImg({
				size,
				avatarTemplate
			}, getURL);
		}
		static setUnicode(replacements) {
			emojiUnicodeReplacer = buildEmojiUnicodeReplacer(replacements);
		}
		static resetTranslations() {
			resetTranslationTree();
		}
		static performEmojiUnescape(text, options) {
			runtime.paths = options.paths || {};
			options.getURL = getURL;
			return performEmojiUnescape(text, options);
		}
		static performEmojiEscape(text, options) {
			return performEmojiEscape(text, options);
		}
		static scanHashtags(raw) {
			return scanHashtags(raw).map((candidate) => candidate.ref);
		}
		static spliceHashtags(raw, replacements) {
			return spliceHashtags(raw, replacements);
		}
	};

// ../discourse/app/deprecation-workflow.js
	var deprecation_workflow_exports = /* @__PURE__ */ __exportAll$1({
		DiscourseDeprecationWorkflow: () => DiscourseDeprecationWorkflow,
		default: () => DeprecationWorkflow
	});
	/**
	* Valid environment names for deprecation workflows.
	* @type {string[]}
	*/
	const VALID_ENVS = [
		"development",
		"qunit-test",
		"rails-test",
		"test",
		"production",
		"unset"
	];
	/**
	* Valid handler types specifically for Ember CLI workflows.
	* @type {string[]}
	*/
	const VALID_EMBER_CLI_WORKFLOW_HANDLERS = [
		"silence",
		"log",
		"throw"
	];
	/**
	* Valid handler types for deprecation workflows.
	* @type {string[]}
	*/
	const VALID_HANDLERS = [
		...VALID_EMBER_CLI_WORKFLOW_HANDLERS,
		"dont-throw",
		"dont-count",
		"count",
		"notify-admin"
	];
	/**
	* Handles deprecation workflows in Discourse.
	* @class
	*/
	var DiscourseDeprecationWorkflow = class {
		#environment;
		#workflows;
		#activeWorkflows;
		/**
		* Creates a new DiscourseDeprecationWorkflow instance.
		* @param {Object[]} workflows - Array of workflow configurations
		* @param {(string|string[])} workflows[].handler - Handler type(s) for the workflow
		* @param {(string|RegExp)} workflows[].matchId - ID or pattern to match deprecations
		* @param {(string|string[])} [workflows[].env] - Environment(s) where the workflow applies
		*/
		constructor(workflows) {
			workflows.forEach(this.#validateWorkflow);
			this.#workflows = workflows;
			this.#updateActiveWorkflows();
		}
		/**
		* Gets the list of active workflows.
		* @returns {Array<{ handler: string[], matchId: string | RegExp, env: string[] }>} Array of active workflow configurations
		*/
		get list() {
			return this.#activeWorkflows;
		}
		/**
		* Gets Ember-specific workflows formatted for Ember CLI.
		* @returns {Array<{ handler: string, matchId: string | RegExp, env: string[] }>} Array of formatted Ember workflow configurations
		*/
		get emberWorkflowList() {
			return this.#activeWorkflows.flatMap((workflow) => {
				return workflow.handler.map((handler) => ({
					matchId: workflow.matchId,
					handler,
					env: workflow.env
				}));
			}).filter((workflow) => VALID_EMBER_CLI_WORKFLOW_HANDLERS.includes(workflow.handler));
		}
		/**
		* Sets the current environment and updates active workflows.
		* @param {{ isProduction: () => boolean, isTesting: () => boolean, isRailsTesting: () => boolean } | null | undefined} environment - Environment object
		*/
		setEnvironment(environment) {
			this.#environment = environment;
			this.#updateActiveWorkflows();
		}
		/**
		* Checks if a deprecation should be logged.
		* @param {string} deprecationId - ID of the deprecation
		* @return {boolean} True if deprecation should be logged
		*/
		shouldLog(deprecationId) {
			const workflow = this.#find(deprecationId);
			return !workflow || workflow.handler.includes("log");
		}
		/**
		* Checks if a deprecation should be silenced.
		* @param {string} deprecationId - ID of the deprecation
		* @return {boolean} True if deprecation should be silenced
		*/
		shouldSilence(deprecationId) {
			return !!this.#find(deprecationId)?.handler?.includes("silence");
		}
		/**
		* Checks if a deprecation should be counted.
		*
		* @param {string} deprecationId - ID of the deprecation
		* @return {boolean} True if deprecation should be counted
		*/
		shouldCount(deprecationId) {
			const workflow = this.#find(deprecationId);
			if (!workflow) return true;
			if (workflow.handler?.includes("dont-count")) return false;
			const silenced = workflow.handler?.includes("silence") ?? false;
			const count = workflow.handler?.includes("count") ?? false;
			return !silenced || count;
		}
		/**
		* Checks if a deprecation should throw an error.
		*
		* @param {string} deprecationId - ID of the deprecation
		* @param {boolean} [includeUnsilenced=false] - Whether to throw for unsilenced deprecations
		* @return {boolean} True if deprecation should throw
		*/
		shouldThrow(deprecationId, includeUnsilenced = false) {
			const workflow = this.#find(deprecationId);
			if (workflow?.handler?.includes("dont-throw")) return false;
			if (includeUnsilenced) return !this.shouldSilence(deprecationId);
			return !!workflow?.handler?.includes("throw");
		}
		/**
		* Checks if a deprecation should notify admins.
		*
		* @param {string} deprecationId - ID of the deprecation
		* @return {boolean} True if deprecation should notify admins
		*/
		shouldNotifyAdmin(deprecationId) {
			return !!this.#find(deprecationId)?.handler?.includes("notify-admin");
		}
		/**
		* Finds the workflow matching a deprecation ID.
		* @param {string} deprecationId - ID of the deprecation
		* @return {Object|undefined} Matching workflow configuration if found
		* @private
		*/
		#find(deprecationId) {
			return this.#activeWorkflows.find((workflow) => {
				if (workflow.matchId instanceof RegExp) return workflow.matchId.test(deprecationId);
				return workflow.matchId === deprecationId;
			});
		}
		/**
		* Updates the list of active workflows based on current environment.
		* @private
		*/
		#updateActiveWorkflows() {
			const environment = this.#environment;
			this.#activeWorkflows = this.#workflows.filter((workflow) => {
				let targetEnvs = workflow.env;
				if (targetEnvs.length === 0) return true;
				if (!environment) return targetEnvs.includes("unset");
				if (environment.isProduction()) return targetEnvs.includes("production");
				if (environment.isTesting()) return targetEnvs.includes("qunit-test") || targetEnvs.includes("test");
				if (environment.isRailsTesting()) return targetEnvs.includes("rails-test") || targetEnvs.includes("test");
				return targetEnvs.includes("development");
			});
		}
		/**
		* Validates a workflow configuration object.
		* Ensures handler types, matchId patterns, and environments are valid.
		* Automatically converts single values to arrays for handler and env properties.
		*
		* @param {Object} workflow - The workflow configuration to validate
		* @param {(string|string[])} workflow.handler - Handler type(s) for the workflow
		* @param {(string|RegExp)} workflow.matchId - ID or pattern to match deprecations
		* @param {(string|string[])} [workflow.env] - Environment(s) where the workflow applies
		* @throws {Error} If handler is not in VALID_HANDLERS list
		* @throws {Error} If incompatible handler combinations are used (e.g., "log" with "silence")
		* @throws {Error} If matchId is not a string or RegExp
		* @throws {Error} If env is not in VALID_ENVS list
		* @private
		*/
		#validateWorkflow(workflow) {
			workflow.handler ||= [];
			workflow.handler = Array.isArray(workflow.handler) ? workflow.handler : [workflow.handler];
			workflow.handler.forEach((handler) => {
				if (!VALID_HANDLERS.includes(handler)) throw new Error(`Deprecation Workflow: \`handler\` ${handler} must be one of ${VALID_HANDLERS.join(", ")}`);
			});
			for (const [handler1, handler2] of [["log", "silence"], ["notify-admin", "silence"]]) if (workflow.handler.includes(handler1) && workflow.handler.includes(handler2)) throw new Error(`Deprecation Workflow: \`handler\` ${workflow.handler} must not include both \`${handler1}\` and \`${handler2}\``);
			if (typeof workflow.matchId !== "string" && !(workflow.matchId instanceof RegExp)) throw new Error(`Deprecation Workflow: \`matchId\` ${workflow.matchId} must be a string or a regex`);
			workflow.env ||= [];
			workflow.env = Array.isArray(workflow.env) ? workflow.env : [workflow.env];
			workflow.env.forEach((env) => {
				if (!VALID_ENVS.includes(env)) throw new Error(`Deprecation Workflow: \`env\` ${env} must be one of ${VALID_ENVS.join(", ")}`);
			});
		}
	};
	const DeprecationWorkflow = new DiscourseDeprecationWorkflow([
		{
			handler: "silence",
			matchId: "discourse.select-kit"
		},
		{
			handler: "silence",
			matchId: "discourse.decorate-widget.hamburger-widget-links"
		},
		{
			handler: "silence",
			matchId: "deprecate-import-meta-from-ember"
		},
		{
			handler: "silence",
			matchId: "discourse.ace-editor",
			env: "qunit-test"
		},
		...[
			"discourse.bound-date",
			"discourse.component-template-resolving",
			"discourse.deprecated-resolver-normalization",
			"discourse.ember-computed-decorators",
			"discourse.form-kit.legacy-field-yield",
			"discourse.format-age",
			"discourse.hbs-extension",
			"discourse.es6-extension",
			"discourse.html-safe-helper",
			"discourse.modify-class-model",
			"discourse.native-array-extensions.firstObject",
			"discourse.native-array-extensions.lastObject",
			"discourse.plugin-outlet-args",
			"discourse.plugin-outlet-classic-args-clash",
			"discourse.plugin-outlet-classic-hooks",
			"discourse.post-stream.first-post-id",
			"discourse.register-connector-class-legacy",
			"discourse.resolver-resolutions",
			"discourse.static-viewport-initialization",
			"discourse.template-action"
		].map((matchId) => ({
			handler: "notify-admin",
			matchId
		})),
		{
			handler: [
				"dont-count",
				"dont-throw",
				"notify-admin"
			],
			matchId: /fake.deprecation.*/,
			env: "test"
		}
	]);

// \0virtual:discourse-modules
	var _virtual_discourse_modules_default = {
		"../discourse/app/deprecation-workflow.js": deprecation_workflow_exports,
		"../discourse/app/lib/avatar-utils.js": avatar_utils_exports,
		"../discourse/app/lib/case-converter.js": case_converter_exports,
		"../discourse/app/lib/escape.js": escape_exports,
		"../discourse/app/lib/get-url.js": get_url_exports,
		"../discourse/app/lib/object.js": object_exports,
		"../discourse/app/static/markdown-it/features.js": features_exports$1
	};

// shims/deprecated.js
	var deprecated_exports = /* @__PURE__ */ __exportAll$1({
		clearBacklog: () => clearBacklog,
		default: () => deprecated,
		isDeprecationSilenced: () => isDeprecationSilenced,
		registerDeprecationHandler: () => registerDeprecationHandler,
		registerUniversalDeprecationHandler: () => registerUniversalDeprecationHandler,
		unregisterUniversalDeprecationHandler: () => unregisterUniversalDeprecationHandler,
		withSilencedDeprecations: () => withSilencedDeprecations,
		withSilencedDeprecationsAsync: () => withSilencedDeprecationsAsync
	});
	function deprecated(msg, options = {}) {
		const { id, since, url } = options;
		const parts = ["DEPRECATION NOTICE:", msg];
		if (since) parts.push(`[deprecated since Discourse ${since}]`);
		if (id) parts.push(`[deprecation id: ${id}]`);
		if (url) parts.push(`[info: ${url}]`);
		console.warn(parts.join(" "));
	}
	function registerDeprecationHandler() {}
	function registerUniversalDeprecationHandler() {}
	function unregisterUniversalDeprecationHandler() {}
	function clearBacklog() {}
	function withSilencedDeprecations(_ids, callback) {
		return callback();
	}
	async function withSilencedDeprecationsAsync(_ids, callback) {
		return callback();
	}
	function isDeprecationSilenced() {
		return false;
	}

// register-modules.js
	const ptModules = /* #__PURE__ */ Object.assign({
		"../discourse/pretty-text/allow-lister.ts": allow_lister_exports,
		"../discourse/pretty-text/censored-words.ts": censored_words_exports,
		"../discourse/pretty-text/emoji/data.ts": data_exports,
		"../discourse/pretty-text/emoji/version.ts": version_exports,
		"../discourse/pretty-text/emoji.ts": emoji_exports$1,
		"../discourse/pretty-text/guid.ts": guid_exports,
		"../discourse/pretty-text/inline-oneboxer.ts": inline_oneboxer_exports,
		"../discourse/pretty-text/mentions.ts": mentions_exports$1,
		"../discourse/pretty-text/oneboxer-cache.ts": oneboxer_cache_exports,
		"../discourse/pretty-text/sanitizer.ts": sanitizer_exports,
		"../discourse/pretty-text/text-replace.ts": text_replace_exports
	});
	const mdModules = /* #__PURE__ */ Object.assign({
		"../discourse-markdown-it/src/ai-badge.js": ai_badge_exports,
		"../discourse-markdown-it/src/engine.js": engine_exports,
		"../discourse-markdown-it/src/features/anchor.js": anchor_exports,
		"../discourse-markdown-it/src/features/bbcode-block.js": bbcode_block_exports,
		"../discourse-markdown-it/src/features/bbcode-inline.js": bbcode_inline_exports,
		"../discourse-markdown-it/src/features/censored.js": censored_exports,
		"../discourse-markdown-it/src/features/code.js": code_exports,
		"../discourse-markdown-it/src/features/custom-typographer-replacements.js": custom_typographer_replacements_exports,
		"../discourse-markdown-it/src/features/d-wrap.js": d_wrap_exports,
		"../discourse-markdown-it/src/features/emoji.js": emoji_exports,
		"../discourse-markdown-it/src/features/hashtag-autocomplete.js": hashtag_autocomplete_exports,
		"../discourse-markdown-it/src/features/html-img.js": html_img_exports,
		"../discourse-markdown-it/src/features/image-controls.js": image_controls_exports,
		"../discourse-markdown-it/src/features/image-grid.js": image_grid_exports,
		"../discourse-markdown-it/src/features/index.js": features_exports,
		"../discourse-markdown-it/src/features/mentions.js": mentions_exports,
		"../discourse-markdown-it/src/features/newline.js": newline_exports,
		"../discourse-markdown-it/src/features/onebox.js": onebox_exports,
		"../discourse-markdown-it/src/features/paragraph.js": paragraph_exports,
		"../discourse-markdown-it/src/features/quotes.js": quotes_exports,
		"../discourse-markdown-it/src/features/table.js": table_exports,
		"../discourse-markdown-it/src/features/text-post-process.js": text_post_process_exports,
		"../discourse-markdown-it/src/features/upload-protocol.js": upload_protocol_exports,
		"../discourse-markdown-it/src/features/watched-words.js": watched_words_exports,
		"../discourse-markdown-it/src/index.js": src_exports,
		"../discourse-markdown-it/src/options.js": options_exports,
		"../discourse-markdown-it/src/setup.js": setup_exports
	});
	function defineMultiple(prefix, base, mods) {
		for (const [key, mod] of Object.entries(mods)) define(`${prefix}/${key.slice(base.length).replace(/\.[jt]s$/, "")}`, () => mod);
	}
	function registerCoreModules() {
		defineMultiple("pretty-text", "../discourse/pretty-text/", ptModules);
		defineMultiple("discourse-markdown-it", "../discourse-markdown-it/src/", mdModules);
		defineMultiple("discourse", "../discourse/app/", _virtual_discourse_modules_default);
		define("discourse/lib/deprecated", () => deprecated_exports);
		globalThis.I18n = I18n;
		define("I18n", () => ({ default: I18n }));
		define("discourse-i18n", () => i18n_exports);
		define("discourse/lib/helpers", () => helpers_exports$1);
		define("markdown-it", () => ({ default: MarkdownItCallable }));
		define("xss", () => ({ default: import_lib.default }));
	}

// entry.js
	registerCoreModules();
	globalThis.__PrettyText = PrettyTextRubyInterface;

})();