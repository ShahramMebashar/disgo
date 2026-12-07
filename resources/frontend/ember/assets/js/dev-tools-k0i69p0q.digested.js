import{Gt as e,Ht as t,Kt as n,Mt as r,Ut as i,Wt as a,qt as o}from"./discourse-16vfrns5.digested.js";import{f as s,p as c,s as l,v as u,y as d}from"./chunk-4o5u717n.digested.js";import{Bc as f,Wa as p,ds as m}from"./chunk-63c302gt.digested.js";import{An as h,E as g,Vi as _,f as v,g as y,v as b}from"./chunk-6bi88x8f.digested.js";import{d as x,l as S,r as C,t as w,u as T}from"./chunk-11n2dj65.digested.js";import{t as E}from"./chunk-5ms7sj4b.digested.js";import{B as D,F as ee,Ft as te,L as ne,Rt as re,Tt as ie,X as O,kt as k,wt as ae,xt as A}from"./chunk-11tpravv.digested.js";import{Bi as oe,Dn as se,Na as ce,Yn as le,gi as j,ti as ue}from"./chunk-5n9hc094.digested.js";import{r as de}from"./chunk-39nvp8h8.digested.js";import{vi as fe}from"./chunk-57dy8f9e.digested.js";import{an as M,st as N}from"./chunk-2983xwoy.digested.js";import{N as pe}from"./chunk-25boyeqz.digested.js";const P=document.createElement(`style`);P.innerHTML=`/*
  This CSS file is loaded dynamically when loadDevTools() is run in the console.
  It is not part of our normal CSS build process, so SCSS variables are not available.
  Native CSS nesting can be used safely, because developers who use this tool are expected to have modern browsers.
*/

:root {
  /* Colors by usage */
  --dev-tools-plugin-outlet-color: #16a34a;
  --dev-tools-plugin-outlet-hover-color: #15803d;
  --dev-tools-wrapper-outlet-color: #2563eb;
  --dev-tools-wrapper-outlet-hover-color: #1d4ed8;
  --dev-tools-block-color: #d97706;
  --dev-tools-block-hover-color: #b45309;
  --dev-tools-ghost-color: #dc2626;
  --dev-tools-ghost-hover-color: #b91c1c;
  --dev-tools-block-outlet-color: #f59e0b;

  /* Shared values */
  --dev-tools-badge-font-size: 0.75rem;
  --dev-tools-badge-padding: 2px 5px;
  --dev-tools-badge-radius: 0 0 4px 0;
  --dev-tools-shadow: 1px 1px 2px rgb(0 0 0 / 0.5);
  --dev-tools-bg-opacity: 0.05;
  --dev-tools-container-margin: 2px;
  --dev-tools-mono-font:
    "Courier New", courier, "Lucida Console", monaco, monospace;
}

/* Dev Tools Toolbar */
.dev-tools-toolbar {
  position: fixed;
  z-index: 999999;
  display: flex;
  flex-direction: column;
  background-color: var(--primary-200);
  border-radius: 0 5px 5px 0;
  box-shadow: var(--dev-tools-shadow);
  opacity: 0.8;
  transition: opacity 0.2s ease-in-out;

  &.--dragging {
    opacity: 0.5;
  }
}

.dev-tools-toolbar button,
.dev-tools-toolbar .dev-tools-toolbar__link {
  background: none;
  border: none;
  padding: 5px;
  color: var(--primary-700);
  text-align: center;
  text-decoration: none;

  .d-icon {
    color: inherit !important;
  }

  &:hover:not(.gripper) {
    background-color: var(--primary-50);
  }

  &.gripper {
    cursor: grab;
    padding-block: 0;
    border-bottom: 1px dotted var(--primary-low-mid);
    color: var(--primary-500);
  }

  &.--active {
    background-color: var(--primary-100);
    color: var(--tertiary);

    .d-icon {
      font-weight: bold;
    }
  }
}

/* Shared Base Styles */

/* Base styles for all debug container boundaries */
.plugin-outlet-debug,
.block-debug-info,
.block-debug-ghost,
.block-outlet-debug {
  position: relative;
  margin: var(--dev-tools-container-margin);
}

/* Base styles for all debug badges */
.plugin-outlet-debug__badge,
.block-debug-badge,
.block-debug-ghost__badge,
.block-outlet-debug__badge {
  position: absolute;
  top: -1px;
  left: -1px;
  z-index: 1000;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: white !important;
  padding: var(--dev-tools-badge-padding) !important;
  font-size: var(--dev-tools-badge-font-size) !important;
  font-weight: bold;
  border-radius: var(--dev-tools-badge-radius);
  cursor: pointer;
  text-shadow: var(--dev-tools-shadow);

  .d-icon {
    color: white !important;
    font-size: var(--dev-tools-badge-font-size) !important;
    font-weight: bold;
    width: var(--dev-tools-badge-font-size) !important;
    filter: drop-shadow(var(--dev-tools-shadow));
  }
}

/* Plugin Outlet Debug */
.plugin-outlet-debug {
  border: 1px dashed var(--dev-tools-plugin-outlet-color);
  background: rgb(22 163 74 / var(--dev-tools-bg-opacity));

  /* Wrapper outlets are compact inline markers */
  &.--wrapper {
    border: none;
    background: none;

    .plugin-outlet-debug__badge {
      position: static;
      background: var(--dev-tools-wrapper-outlet-color);
      border-radius: 4px;

      &:hover {
        background: var(--dev-tools-wrapper-outlet-hover-color);
      }
    }
  }
}

.plugin-outlet-debug__badge {
  background: var(--dev-tools-plugin-outlet-color);

  &:hover {
    background: var(--dev-tools-plugin-outlet-hover-color);
  }
}

/* Block Debug Overlay */
.block-debug-info {
  border: 1px dotted var(--dev-tools-block-color);
  background: rgb(217 119 6 / var(--dev-tools-bg-opacity));
  padding: 2px;

  &.--rendered {
    border-color: var(--dev-tools-block-color);
  }
}

.block-debug-badge {
  background: var(--dev-tools-block-color);

  &:hover {
    background: var(--dev-tools-block-hover-color);
  }
}

/* Ghost blocks (hidden/failed conditions) */
.block-debug-ghost {
  border: 1px dashed var(--dev-tools-ghost-color);
  background: repeating-linear-gradient(
    45deg,
    transparent,
    transparent 10px,
    rgb(220 38 38 / var(--dev-tools-bg-opacity)) 10px,
    rgb(220 38 38 / var(--dev-tools-bg-opacity)) 20px
  );
  padding: 2px;
  min-height: 30px;
}

.block-debug-ghost__badge {
  background: var(--dev-tools-ghost-color);

  &:hover {
    background: var(--dev-tools-ghost-hover-color);
  }
}

.block-debug-ghost__children {
  margin-top: 4px;
}

/* Nested ghost blocks: reduced padding */
.block-debug-ghost__children .block-debug-ghost {
  padding: 2px;
}

/* Odd depth levels: flip stripe direction */
.block-debug-ghost__children > .block-debug-ghost {
  background: repeating-linear-gradient(
    -45deg,
    transparent,
    transparent 10px,
    rgb(220 38 38 / var(--dev-tools-bg-opacity)) 10px,
    rgb(220 38 38 / var(--dev-tools-bg-opacity)) 20px
  );
}

/* Even depth levels: original stripe direction */
.block-debug-ghost__children
  > .block-debug-ghost
  > .block-debug-ghost__children
  > .block-debug-ghost {
  background: repeating-linear-gradient(
    45deg,
    transparent,
    transparent 10px,
    rgb(220 38 38 / var(--dev-tools-bg-opacity)) 10px,
    rgb(220 38 38 / var(--dev-tools-bg-opacity)) 20px
  );
}

/* Block Outlet boundaries */
.block-outlet-debug {
  border: 1px dashed var(--dev-tools-block-outlet-color);
  padding: 2px;
  min-height: 20px;
  background: rgb(245 158 11 / var(--dev-tools-bg-opacity));

  &.--validation-failed {
    border: 1px dashed var(--dev-tools-ghost-color);
    background: repeating-linear-gradient(
      45deg,
      transparent,
      transparent 10px,
      rgb(220 38 38 / var(--dev-tools-bg-opacity)) 10px,
      rgb(220 38 38 / var(--dev-tools-bg-opacity)) 20px
    );
  }
}

.block-outlet-debug__badge {
  background: var(--dev-tools-block-outlet-color);

  &.--error {
    background: var(--dev-tools-ghost-color);

    &:hover {
      background: var(--dev-tools-ghost-hover-color);
    }
  }
}

/* Block Debug Tooltip */
.block-debug-tooltip {
  display: flex;
  flex-direction: column;
  gap: 12px;
  font-size: 13px;
  min-width: 280px;
  max-width: 450px;

  &.--ghost {
    .block-debug-tooltip__header {
      color: #f44336;
    }
  }
}

.block-debug-tooltip__header {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-weight: bold;
  color: var(--dev-tools-block-color);

  &.--failed {
    color: var(--dev-tools-ghost-color);
  }

  .d-icon {
    font-size: var(--dev-tools-badge-font-size) !important;
  }
}

.block-debug-tooltip__row {
  display: flex;
  align-items: center;
  gap: 6px;
}

.block-debug-tooltip__title {
  font-size: 14px;
}

.block-debug-tooltip__location {
  font-weight: normal;
  font-size: 12px;
  opacity: 0.7;
  margin-left: 20px;
}

.block-debug-tooltip__status {
  font-size: 10px;
  padding: 1px 4px;
  background: var(--dev-tools-ghost-color);
  color: white;
  border-radius: 2px;
  text-transform: uppercase;
}

.block-debug-tooltip__section {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.block-debug-tooltip__section-title {
  font-size: 11px;
  font-weight: bold;
  text-transform: uppercase;
  opacity: 0.6;

  .--passed {
    color: var(--success);
  }

  .--failed {
    color: var(--danger);
  }
}

.block-debug-tooltip__empty {
  font-style: italic;
  opacity: 0.6;
}

.block-debug-tooltip__hint {
  font-size: 11px;
  font-style: italic;
  opacity: 0.7;
  border-top: 1px solid var(--primary-low);
  padding-top: 8px;
}

/* Block Debug Conditions Tree */
.block-debug-conditions {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-family: var(--dev-tools-mono-font);
  font-size: 12px;

  &.--passed {
    .block-debug-condition__type {
      color: var(--success);
    }
  }

  &.--failed {
    .block-debug-condition__type {
      color: var(--danger);
    }
  }
}

.block-debug-condition {
  display: flex;
  align-items: center;
  gap: 4px;

  &.--combinator {
    .block-debug-condition__type {
      font-weight: bold;
    }
  }
}

.block-debug-condition__type {
  &.--combinator {
    color: #607d8b;
  }
}

.block-debug-condition__args {
  opacity: 0.7;
  font-size: 11px;
}

.block-debug-menu,
.upcoming-changes-debug-menu {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 8px;
  min-width: 160px;

  label {
    display: flex;
    align-items: center;
    gap: 8px;
    cursor: pointer;
    font-size: 13px;

    &:hover {
      color: var(--primary);
    }

    input[type="checkbox"] {
      margin: 0;
    }
  }
}

.fk-d-menu[data-identifier="block-debug-menu"] {
  z-index: 1000001;
}

/*
 * Shared Outlet Components
 * Used by both PluginOutlet and BlockOutlet debug overlays.
 */

/* Shared Outlet Info Tooltip Structure */
.outlet-info__wrapper {
  display: flex;
  flex-direction: column;
  min-width: 250px;
}

.outlet-info__heading {
  font-size: 14px;
  font-weight: bold;
  display: flex;
  gap: 5px;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--primary-low);
  margin-bottom: 8px;

  .title {
    flex-grow: 1;
    display: flex;
    align-items: center;
    gap: 5px;
  }

  .github-link {
    color: var(--primary-medium);
  }

  /* Type-specific heading colors */
  &.--plugin-outlet {
    color: var(--dev-tools-plugin-outlet-color);
  }

  &.--wrapper-outlet {
    color: var(--dev-tools-wrapper-outlet-color);
  }

  &.--block-outlet {
    color: var(--dev-tools-block-outlet-color);
  }

  &.--error {
    color: var(--dev-tools-ghost-color);
  }
}

.outlet-info__content {
  display: flex;
  flex-direction: column;
  gap: 12px;
  font-size: 13px;
  max-width: 100%;
  overflow: hidden;
}

.outlet-info__section {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.outlet-info__section-title {
  font-size: 11px;
  font-weight: bold;
  text-transform: uppercase;
  color: var(--primary-medium);
  letter-spacing: 0.5px;
}

.outlet-info__stat {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--primary-high);
}

.outlet-info__empty {
  font-style: italic;
  color: var(--primary-medium);
}

.outlet-info__status {
  font-size: 10px;
  padding: 2px 6px;
  background: var(--dev-tools-ghost-color);
  color: white;
  border-radius: 2px;
  text-transform: uppercase;
  font-weight: bold;
  margin-left: auto;
}

.outlet-info__error {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

pre.outlet-info__error-message {
  margin: 0;
  padding: 8px;
  background: none;
  border: none;
  font-size: 11px;
  line-height: 1.4;
  font-family: var(--dev-tools-mono-font);
  white-space: pre-wrap;
  word-break: break-word;
  max-height: 300px;
  overflow-y: auto;
}

.outlet-info__deprecation-banner {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 8px;
  background: var(--danger-low);
  border: 1px solid var(--danger-medium);
  border-radius: 4px;
  color: var(--danger);
  font-size: 12px;
  line-height: 1.4;

  .d-icon {
    flex-shrink: 0;
  }
}

.outlet-info__since {
  color: var(--primary-medium);
  font-size: 11px;
}

.outlet-info__aliases {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;

  code {
    font-size: 12px;
    padding: 1px 4px;
    background: var(--primary-very-low);
    border-radius: 3px;
  }
}

.outlet-info__alias {
  display: flex;
  align-items: center;
  gap: 6px;
}

.outlet-info__alias-deprecated {
  display: flex;
  align-items: center;
  gap: 4px;
  color: var(--danger);
  font-size: 11px;

  .d-icon {
    font-size: 10px;
  }
}

/* Shared Outlet Args Table */
.outlet-args-table {
  display: flex;
  flex-direction: column;
  gap: 4px;

  &.--empty {
    font-style: italic;
    color: var(--primary-medium);
  }
}

.outlet-args-table__row {
  display: flex;
  gap: 8px;
  padding: 2px 4px;
  border-radius: 2px;
  cursor: pointer;
  background: none;
  border: none;
  width: 100%;
  text-align: left;
  font: inherit;
  color: inherit;

  &:hover {
    background: var(--primary-very-low);
  }

  &.--deprecated {
    .outlet-args-table__key {
      color: var(--tertiary);
      text-decoration: line-through;
    }
  }
}

.outlet-args-table__key {
  display: flex;
  align-items: center;
  gap: 4px;
  font-weight: bold;
  color: #2196f3;
  white-space: nowrap;
}

.outlet-args-table__deprecated-badge {
  color: var(--tertiary);
  font-size: 10px;

  .d-icon {
    width: 10px !important;
    height: 10px !important;
  }
}

.outlet-args-table__value {
  font-family: var(--dev-tools-mono-font);
  font-size: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  flex: 1;
}

.outlet-args-table__type {
  font-size: 10px;
  opacity: 0.5;
  margin-right: 4px;
}

.outlet-args-table__deprecation-info {
  font-size: 11px;
  font-style: italic;
  color: var(--tertiary);
  padding-left: 8px;
  margin-top: -2px;
  margin-bottom: 4px;
}

.outlet-args-table__deprecation-version {
  opacity: 0.7;
}
`,P.dataset.rolldownModuleId=`app/static/dev-tools/styles.css`,document.head.append(P);const F=new class e{static#e=`discourse__dev_tools_state`;static{S(this.prototype,`_pluginOutletDebug`,[_])}#t=(x(this,`_pluginOutletDebug`),void 0);static{S(this.prototype,`_blockDebug`,[_])}#n=(x(this,`_blockDebug`),void 0);static{S(this.prototype,`_blockVisualOverlay`,[_])}#r=(x(this,`_blockVisualOverlay`),void 0);static{S(this.prototype,`_blockGhostBlocks`,[_])}#i=(x(this,`_blockGhostBlocks`),void 0);static{S(this.prototype,`_blockOutletBoundaries`,[_])}#a=(x(this,`_blockOutletBoundaries`),void 0);constructor(){let e=this.#o();this._pluginOutletDebug=e.pluginOutletDebug??!1,this._blockDebug=e.blockDebug??!1,this._blockVisualOverlay=e.blockVisualOverlay??!1,this._blockGhostBlocks=e.blockGhostBlocks??!1,this._blockOutletBoundaries=e.blockOutletBoundaries??!1}get pluginOutletDebug(){return this._pluginOutletDebug}set pluginOutletDebug(e){this._pluginOutletDebug=e,this.#s()}get blockDebug(){return this._blockDebug}set blockDebug(e){this._blockDebug=e,this.#s()}get blockVisualOverlay(){return this._blockVisualOverlay}set blockVisualOverlay(e){this._blockVisualOverlay=e,this.#s()}get blockGhostBlocks(){return this._blockGhostBlocks}set blockGhostBlocks(e){this._blockGhostBlocks=e,this.#s()}get blockOutletBoundaries(){return this._blockOutletBoundaries}set blockOutletBoundaries(e){this._blockOutletBoundaries=e,this.#s()}#o(){try{let t=window.sessionStorage?.getItem(e.#e);return t?JSON.parse(t):{}}catch(e){return console.warn(`[DevTools] Failed to parse persisted state from sessionStorage. Using defaults.`,e),{}}}#s(){try{window.sessionStorage?.setItem(e.#e,JSON.stringify({pluginOutletDebug:this._pluginOutletDebug,blockDebug:this._blockDebug,blockVisualOverlay:this._blockVisualOverlay,blockGhostBlocks:this._blockGhostBlocks,blockOutletBoundaries:this._blockOutletBoundaries}))}catch{}}};Object.preventExtensions(F);let me=1;const I={varName:`color: #ce6edf; font-weight: bold`,keyName:`color: #46a7f5`,reset:``};function he({key:e,value:t,prefix:n}){let r=`arg${me++}`;r in window&&window[r]!==void 0&&console.warn(`DevTools: Overwriting existing global "${r}"`),window[r]=t;let i=n?`[${n}] `:``;return console.log(`${i}%c${e}%c saved to %c${r}%c`,I.keyName,I.reset,I.varName,I.reset,t),r}function L(e,t={}){let{expandArrays:n=!1,handleSymbols:r=!1,handleRegExp:i=!1}=t;if(e===null)return`null`;if(e===void 0)return`undefined`;if(r&&typeof e==`symbol`)return`Symbol(${e.description||``})`;if(typeof e==`string`)return`"${e.length>50?e.slice(0,50)+`...`:e}"`;if(typeof e==`number`||typeof e==`boolean`)return String(e);if(Array.isArray(e))return n?`[${e.map(e=>L(e,t)).join(`, `)}]`:`Array(${e.length})`;if(i&&e instanceof RegExp)return e.toString();if(typeof e==`function`)return`fn ${e.name||`anonymous`}()`;if(typeof e==`object`){let t=e.constructor?.name;return t&&t!==`Object`?`${t} {...}`:`{...}`}return String(e)}function ge(e){return e===null?`null`:e===void 0?`undefined`:Array.isArray(e)?`array`:typeof e}var R=class extends E{get entries(){let e=[],t=this.args.args,n=t?.[s],r=new Set(n&&typeof n==`object`?Object.keys(n):[]);if(t&&typeof t==`object`)for(let n of Object.keys(t)){if(r.has(n))continue;let i=t[n],a=u(i),o=a?i.value:i;e.push({key:n,value:o,displayValue:L(o),typeInfo:ge(o),isDeprecated:a,deprecationInfo:a?this.#e(i):null})}if(n&&typeof n==`object`){for(let[t,r]of Object.entries(n))if(u(r)){let n=r.value;e.push({key:t,value:n,displayValue:L(n),typeInfo:ge(n),isDeprecated:!0,deprecationInfo:this.#e(r)})}}return e}logValue(e){he({key:e.key,value:e.value,prefix:this.args.prefix})}static{T(this.prototype,`logValue`,[h])}#e(e){return{message:e.message,since:e.options?.since}}static{b(g({id:null,block:`[[[41,[30,0,["entries","length"]],[[[1,"  "],[10,0],[14,0,"outlet-args-table"],[12],[1,"\\n"],[42,[28,[31,2],[[28,[31,2],[[30,0,["entries"]]],null]],null],null,[[[1,"      "],[11,"button"],[16,0,[28,[32,0],["outlet-args-table__row",[52,[30,1,["isDeprecated"]],"--deprecated"]],null]],[16,"title",[52,[30,1,["isDeprecated"]],[30,1,["deprecationInfo","message"]],"Save to global variable"]],[24,4,"button"],[4,[32,1],["click",[28,[32,2],[[30,0,["logValue"]],[30,1]],null]],null],[12],[1,"\\n        "],[10,1],[14,0,"outlet-args-table__key"],[12],[1,"\\n          @"],[1,[30,1,["key"]]],[1,"\\n"],[41,[30,1,["isDeprecated"]],[[[1,"            "],[10,1],[14,0,"outlet-args-table__deprecated-badge"],[12],[1,"\\n              "],[1,[28,[32,3],["triangle-exclamation"],null]],[1,"\\n            "],[13],[1,"\\n"]],[]],null],[1,"        "],[13],[1,"\\n        "],[10,1],[14,0,"outlet-args-table__value"],[12],[1,"\\n          "],[10,1],[14,0,"outlet-args-table__type"],[12],[1,[30,1,["typeInfo"]]],[13],[1,"\\n          "],[1,[30,1,["displayValue"]]],[1,"\\n        "],[13],[1,"\\n      "],[13],[1,"\\n"],[41,[30,1,["isDeprecated"]],[[[1,"        "],[10,0],[14,0,"outlet-args-table__deprecation-info"],[12],[1,"\\n"],[41,[30,1,["deprecationInfo","message"]],[[[1,"            "],[1,[30,1,["deprecationInfo","message"]]],[1,"\\n"]],[]],[[[1,"            Deprecated\\n"]],[]]],[41,[30,1,["deprecationInfo","since"]],[[[1,"            "],[10,1],[14,0,"outlet-args-table__deprecation-version"],[12],[1,"\\n              (since\\n              "],[1,[30,1,["deprecationInfo","since"]]],[1,")\\n            "],[13],[1,"\\n"]],[]],null],[1,"        "],[13],[1,"\\n"]],[]],null]],[1]],null],[1,"  "],[13],[1,"\\n"]],[]],[[[1,"  "],[10,0],[14,0,"outlet-args-table --empty"],[12],[1,"No arguments"],[13],[1,"\\n"]],[]]]],["entry"],["if","each","-track-array"]]`,moduleName:`(unknown template module)`,scope:()=>({dConcatClass:O,on:v,fn:ie,dIcon:D}),isStrictMode:!0}),this)}},z=class extends E{get formattedConditions(){return this.#e(this.args.conditions,0)}#e(e,t){if(!e)return[];let n=[];if(Array.isArray(e))return n.push({type:`AND`,depth:t,children:e.flatMap(e=>this.#e(e,t+1))}),n;let r=e.any;if(r!==void 0)return n.push({type:`OR`,depth:t,children:r.flatMap(e=>this.#e(e,t+1))}),n;let i=e.not;if(i!==void 0)return n.push({type:`NOT`,depth:t,children:this.#e(i,t+1)}),n;let{type:a,...o}=e;return n.push({type:a,args:Object.keys(o).length>0?o:null,depth:t,isLeaf:!0}),n}static{b(g({id:null,block:`[[[10,0],[15,0,[28,[32,0],["block-debug-conditions",[52,[30,1],"--passed","--failed"]],null]],[12],[1,"\\n"],[42,[28,[31,2],[[28,[31,2],[[30,0,["formattedConditions"]]],null]],null],null,[[[1,"    "],[8,[32,1],null,[["@item","@passed"],[[30,2],[30,1]]],null],[1,"\\n"]],[2]],null],[13]],["@passed","item"],["if","each","-track-array"]]`,moduleName:`(unknown template module)`,scope:()=>({dConcatClass:O,ConditionNode:_e}),isStrictMode:!0}),this)}},_e=class e extends E{static FORMAT_OPTIONS={expandArrays:!0,handleSymbols:!0,handleRegExp:!0};get indentStyle(){return y(`padding-left: ${this.args.item.depth*12}px`)}get isCombinator(){return[`AND`,`OR`,`NOT`].includes(this.args.item.type)}get argsDisplay(){let t=this.args.item.args;return t?Object.entries(t).map(([t,n])=>`${t}: ${L(n,e.FORMAT_OPTIONS)}`).join(`, `):null}static{b(g({id:null,block:`[[[10,0],[15,0,[28,[32,0],["block-debug-condition",[52,[30,0,["isCombinator"]],"--combinator","--leaf"]],null]],[15,5,[30,0,["indentStyle"]]],[12],[1,"\\n"],[41,[30,0,["isCombinator"]],[[[1,"    "],[10,1],[14,0,"block-debug-condition__type --combinator"],[12],[1,"\\n      "],[1,[30,1,["type"]]],[1,"\\n    "],[13],[1,"\\n"]],[]],[[[1,"    "],[10,1],[14,0,"block-debug-condition__type"],[12],[1,[30,1,["type"]]],[13],[1,"\\n"],[41,[30,0,["argsDisplay"]],[[[1,"      "],[10,1],[14,0,"block-debug-condition__args"],[12],[1,"("],[1,[30,0,["argsDisplay"]]],[1,")"],[13],[1,"\\n"]],[]],null]],[]]],[13],[1,"\\n"],[41,[30,1,["children"]],[[[42,[28,[31,2],[[28,[31,2],[[30,1,["children"]]],null]],null],null,[[[1,"    "],[8,[32,1],null,[["@item","@passed"],[[30,2],[30,3]]],null],[1,"\\n"]],[2]],null]],[]],null]],["@item","child","@passed"],["if","each","-track-array"]]`,moduleName:`(unknown template module)`,scope:()=>({dConcatClass:O,ConditionNode:e}),isStrictMode:!0}),this)}},ve=class extends E{get hasConditions(){return this.args.conditions!=null}get hasArgs(){return this.args.blockArgs!=null&&Object.keys(this.args.blockArgs).length>0}get hasContainerArgs(){return this.args.containerArgs!=null&&Object.keys(this.args.containerArgs).length>0}get hasOutletArgs(){return this.args.outletArgs!=null&&Object.keys(this.args.outletArgs).length>0}get isEmpty(){return!this.hasConditions&&!this.hasArgs&&!this.hasContainerArgs&&!this.hasOutletArgs}get displayName(){return this.args.blockId?`${this.args.blockName}(#${this.args.blockId})`:this.args.blockName}static{b(g({id:null,block:`[[[10,0],[14,0,"block-debug-info --rendered"],[15,"data-block-name",[30,1]],[12],[1,"\\n  "],[8,[32,0],null,[["@hoverGracePeriod","@identifier","@interactive","@maxWidth","@placement","@triggers","@untriggers"],[150,"block-debug-info",true,500,"bottom-start",[28,[32,1],null,[["mobile","desktop"],[[28,[32,2],["click"],null],[28,[32,2],["hover","click"],null]]]],[28,[32,1],null,[["mobile","desktop"],[[28,[32,2],["click"],null],[28,[32,2],["hover"],null]]]]]],[["trigger","content"],[[[[1,"\\n      "],[10,1],[14,0,"block-debug-badge"],[12],[1,"\\n        "],[1,[28,[32,3],["cube"],null]],[1,"\\n        "],[10,1],[14,0,"block-debug-badge__name"],[12],[1,[30,0,["displayName"]]],[13],[1,"\\n      "],[13],[1,"\\n    "]],[]],[[[1,"\\n      "],[10,0],[14,0,"block-debug-tooltip"],[12],[1,"\\n        "],[10,0],[14,0,"block-debug-tooltip__header"],[12],[1,"\\n          "],[10,0],[14,0,"block-debug-tooltip__row"],[12],[1,"\\n            "],[1,[28,[32,3],["cube"],null]],[1,"\\n            "],[10,1],[14,0,"block-debug-tooltip__title"],[12],[1,"\\n              "],[1,[30,0,["displayName"]]],[1,"\\n            "],[13],[1,"\\n          "],[13],[1,"\\n          "],[10,0],[14,0,"block-debug-tooltip__location"],[12],[1,"\\n            in\\n            "],[1,[30,2]],[1,"\\n          "],[13],[1,"\\n        "],[13],[1,"\\n\\n"],[41,[30,0,["hasConditions"]],[[[1,"          "],[10,0],[14,0,"block-debug-tooltip__section"],[12],[1,"\\n            "],[10,0],[14,0,"block-debug-tooltip__section-title"],[12],[1,"Conditions\\n              "],[10,1],[14,0,"--passed"],[12],[1,"(passed)"],[13],[13],[1,"\\n            "],[8,[32,4],null,[["@conditions","@passed"],[[30,3],true]],null],[1,"\\n          "],[13],[1,"\\n"]],[]],null],[1,"\\n"],[41,[30,0,["hasArgs"]],[[[1,"          "],[10,0],[14,0,"block-debug-tooltip__section"],[12],[1,"\\n            "],[10,0],[14,0,"block-debug-tooltip__section-title"],[12],[1,"Arguments"],[13],[1,"\\n            "],[8,[32,5],null,[["@args"],[[30,4]]],null],[1,"\\n          "],[13],[1,"\\n"]],[]],null],[1,"\\n"],[41,[30,0,["hasContainerArgs"]],[[[1,"          "],[10,0],[14,0,"block-debug-tooltip__section"],[12],[1,"\\n            "],[10,0],[14,0,"block-debug-tooltip__section-title"],[12],[1,"Container Args"],[13],[1,"\\n            "],[8,[32,5],null,[["@args"],[[30,5]]],null],[1,"\\n          "],[13],[1,"\\n"]],[]],null],[1,"\\n"],[41,[30,0,["hasOutletArgs"]],[[[1,"          "],[10,0],[14,0,"block-debug-tooltip__section"],[12],[1,"\\n            "],[10,0],[14,0,"block-debug-tooltip__section-title"],[12],[1,"Outlet Args"],[13],[1,"\\n            "],[8,[32,5],null,[["@args"],[[30,6]]],null],[1,"\\n          "],[13],[1,"\\n"]],[]],null],[1,"\\n"],[41,[30,0,["isEmpty"]],[[[1,"          "],[10,0],[14,0,"block-debug-tooltip__empty"],[12],[1,"\\n            No conditions or arguments\\n          "],[13],[1,"\\n"]],[]],null],[1,"      "],[13],[1,"\\n    "]],[]]]]],[1,"\\n  "],[8,[30,7],null,null,null],[1,"\\n"],[13]],["@blockName","@debugLocation","@conditions","@blockArgs","@containerArgs","@outletArgs","@WrappedComponent"],["if"]]`,moduleName:`(unknown template module)`,scope:()=>({DTooltip:j,hash:k,array:A,dIcon:D,ConditionsTree:z,ArgsTable:R}),isStrictMode:!0}),this)}};const B={blockName:`font-weight: bold`,passed:`color: #50c050; font-weight: bold`,failed:`color: #e05050; font-weight: bold`,combinator:`color: #3070c0; font-weight: bold`,hint:`color: #d4a000; font-style: italic`},V={passed:`✓`,failed:`✗`},H=new class{#e=null;#t=/* @__PURE__ */ new WeakMap;startGroup(e,t,n){this.#e={blockName:e,blockId:t,hierarchy:n,logs:[]}}logCondition({type:e,args:t,result:n,depth:r=0,resolvedValue:i,conditionSpec:a}){if(!this.#e){this.#o(e,t,n);return}let o={type:e,args:t,result:n,depth:r,resolvedValue:i};this.#e.logs.push(o),a&&n===null&&this.#t.set(a,o)}logParamGroup({label:e,matches:t,result:n,depth:r}){this.#e&&this.#e.logs.push({type:`param-group`,label:e,matches:t,result:n,depth:r})}logRouteState({currentPath:e,expectedUrls:t,excludeUrls:n,pages:r,actualPageType:i,actualPageContext:a,depth:o,result:s}){this.#e&&this.#e.logs.push({type:`route-state`,currentPath:e,expectedUrls:t,excludeUrls:n,pages:r,actualPageType:i,actualPageContext:a,depth:o,result:s})}updateCombinatorResult(e,t){if(!this.#e||!e)return;let n=this.#t.get(e);n&&(n.result=t,this.#t.delete(e))}updateConditionResult(e,t){if(!this.#e||!e)return;let n=this.#t.get(e);n&&(n.result=t,this.#t.delete(e))}endGroup(e){if(!this.#e)return;let{blockName:t,hierarchy:n,blockId:r,logs:i}=this.#e;if(i.length===0){this.#e=null;return}let a=e?`RENDERED`:`SKIPPED`,o=e?B.passed:B.failed,s=e?V.passed:V.failed,c=r?`${t}(#${r})`:t;console.groupCollapsed(`[Blocks] %c${s} ${a}%c %c${c}%c in ${n}`,o,``,B.blockName,`font-weight: normal`);let l=[];for(let e=0;e<i.length;e++){let t=i[e],n=i[e+1];for(;l.length>0&&l[l.length-1]>=t.depth;)console.groupEnd(),l.pop();let r=!!n&&n.depth>t.depth;this.#r(t,r),r&&this.#n(t)&&l.push(t.depth)}for(;l.length>0;)console.groupEnd(),l.pop();console.groupEnd(),this.#e=null}logOptionalMissing(e,t,n){let r=t?`${e}(#${t})`:e;console.log(`[Blocks] %c${V.failed} SKIPPED%c %c${r}%c in ${n} %c(optional, not registered)`,B.failed,``,B.blockName,`font-weight: normal`,B.hint)}hasActiveGroup(){return this.#e!==null}#n(e){return![`param-group`,`route-state`].includes(e.type)}#r(e,t=!1){if(e.type===`route-state`){let{currentPath:t,expectedUrls:n,excludeUrls:r,pages:i,actualPageType:a,actualPageContext:o,result:s}=e,c=s?V.passed:V.failed,l=s?B.passed:B.failed;if(i){let e=o!==null,t=e?V.passed:V.failed,n=e?B.passed:B.failed,r;if(e)r=`on ${o?.pageType||i[0]}`;else{let e=a?` (actual: ${a})`:``;r=`not on ${i.join(`, `)}${e}`}console.log(`%c${t}%c ${r}`,n,``);return}let u=r?{excludeUrls:r}:{urls:n};console.log(`%c${c}%c current URL:`,l,``,{actual:t,expected:u});return}if(e.type===`param-group`){let{label:t,matches:n,result:r}=e,i=r?V.passed:V.failed,a=r?B.passed:B.failed;if(n.length===1){let e=n[0];this.#i(e,`${t}: ${e.key}`,i,a);return}console.groupCollapsed(`%c${i}%c ${t} (${n.length} keys)`,a,``);for(let e of n){let t=e.result?V.passed:V.failed,n=e.result?B.passed:B.failed;this.#i(e,e.key,t,n)}console.groupEnd();return}let{type:n,args:r,result:i,resolvedValue:a}=e,o=i?V.passed:V.failed,s=i?B.passed:B.failed,c=[`AND`,`OR`,`NOT`].includes(n),l=t?console.groupCollapsed:console.log;if(c)l.call(console,`%c${o}%c %c${n}`,s,``,B.combinator,r?`(${r})`:``);else{let e=r,t=a?.hasValue,i;i=t&&a?.formatted?a.formatted:t?e&&Object.keys(e).length>0?{...e,actual:a?.value}:{actual:a?.value}:e&&Object.keys(e).length>0?e:``,a?.note?l.call(console,`%c${o}%c ${n} %c⚠ ${a.note}`,s,``,B.hint,i):l.call(console,`%c${o}%c ${n}`,s,``,i)}}#i(e,t,n,r){let{expected:a,actual:o,result:s}=e;if(!s&&i(o,a)){let e=this.#a(a);console.log(`%c${n}%c ${t} %c⚠ type mismatch: actual is ${typeof o}, condition specifies ${e}`,r,``,B.hint,{actual:o,configured:a})}else console.log(`%c${n}%c ${t}`,r,``,{actual:o,configured:a})}#a(e){let t=e?.any??(Array.isArray(e)?e:null);return t&&t.length>0?[...new Set(t.map(e=>typeof e))].join(`/`):typeof e}#o(e,t,n){let r=n?V.passed:V.failed;console.debug(`[Blocks] ${r} ${e}:`,t)}};var ye=class extends E{get hintMessage(){return this.args.failureReason?this.args.failureReason:this.args.failureType===n.OPTIONAL_MISSING?C(`js.blocks.ghost_reasons.optional_missing_hint`):this.args.failureType===n.NO_VISIBLE_CHILDREN?C(`js.blocks.ghost_reasons.no_visible_children_hint`):C(`js.blocks.ghost_reasons.condition_failed_hint`)}get sectionTitle(){return this.args.failureType===n.OPTIONAL_MISSING||this.args.failureType===n.NO_VISIBLE_CHILDREN||this.args.failureReason?C(`js.blocks.ghost.status`):C(`js.blocks.ghost.conditions`)}get statusText(){return this.args.failureType===n.OPTIONAL_MISSING?C(`js.blocks.ghost.not_registered`):this.args.failureType===n.NO_VISIBLE_CHILDREN?C(`js.blocks.ghost.no_visible_children`):this.args.failureReason?C(`js.blocks.ghost.hidden`):C(`js.blocks.ghost.failed`)}get showConditionsTree(){return this.args.failureType!==n.OPTIONAL_MISSING&&this.args.failureType!==n.NO_VISIBLE_CHILDREN&&!this.args.failureReason}get displayName(){return this.args.blockId?`${this.args.blockName}(#${this.args.blockId})`:this.args.blockName}hasArgs(e){return e!=null&&Object.keys(e).length>0}static{b(g({id:null,block:`[[[10,0],[14,0,"block-debug-ghost"],[15,"data-block-name",[30,1]],[12],[1,"\\n  "],[8,[32,0],null,[["@hoverGracePeriod","@identifier","@interactive","@maxWidth","@placement","@triggers","@untriggers"],[150,"block-debug-ghost",true,500,"bottom-start",[28,[32,1],null,[["mobile","desktop"],[[28,[32,2],["click"],null],[28,[32,2],["hover","click"],null]]]],[28,[32,1],null,[["mobile","desktop"],[[28,[32,2],["click"],null],[28,[32,2],["hover"],null]]]]]],[["trigger","content"],[[[[1,"\\n      "],[10,1],[14,0,"block-debug-ghost__badge"],[12],[1,"\\n        "],[1,[28,[32,3],["cube"],null]],[1,"\\n        "],[10,1],[14,0,"block-debug-ghost__name"],[12],[1,"\\n          "],[1,[30,0,["displayName"]]],[1,"\\n        "],[13],[1,"\\n        "],[10,1],[14,0,"block-debug-ghost__status"],[12],[1,"\\n          ("],[1,[28,[32,4],["js.blocks.ghost.hidden"],null]],[1,")\\n        "],[13],[1,"\\n      "],[13],[1,"\\n    "]],[]],[[[1,"\\n      "],[10,0],[14,0,"block-debug-tooltip --ghost"],[12],[1,"\\n        "],[10,0],[14,0,"block-debug-tooltip__header --failed"],[12],[1,"\\n          "],[10,0],[14,0,"block-debug-tooltip__row"],[12],[1,"\\n            "],[1,[28,[32,3],["cube"],null]],[1,"\\n            "],[10,1],[14,0,"block-debug-tooltip__title"],[12],[1,"\\n              "],[1,[30,0,["displayName"]]],[1,"\\n            "],[13],[1,"\\n            "],[10,1],[14,0,"block-debug-tooltip__status"],[12],[1,"\\n              "],[1,[28,[32,4],["js.blocks.ghost.hidden"],null]],[1,"\\n            "],[13],[1,"\\n          "],[13],[1,"\\n          "],[10,0],[14,0,"block-debug-tooltip__location"],[12],[1,"\\n            "],[1,[28,[32,4],["js.blocks.ghost.in_location"],null]],[1,"\\n            "],[1,[30,2]],[1,"\\n          "],[13],[1,"\\n        "],[13],[1,"\\n\\n        "],[10,0],[14,0,"block-debug-tooltip__section"],[12],[1,"\\n          "],[10,0],[14,0,"block-debug-tooltip__section-title"],[12],[1,"\\n            "],[1,[30,0,["sectionTitle"]]],[1,"\\n            "],[10,1],[14,0,"--failed"],[12],[1,"("],[1,[30,0,["statusText"]]],[1,")"],[13],[1,"\\n          "],[13],[1,"\\n"],[41,[30,0,["showConditionsTree"]],[[[1,"            "],[8,[32,5],null,[["@conditions","@passed"],[[30,3],false]],null],[1,"\\n"]],[]],null],[1,"        "],[13],[1,"\\n\\n"],[41,[28,[30,0,["hasArgs"]],[[30,4]],null],[[[1,"          "],[10,0],[14,0,"block-debug-tooltip__section"],[12],[1,"\\n            "],[10,0],[14,0,"block-debug-tooltip__section-title"],[12],[1,"\\n              "],[1,[28,[32,4],["js.blocks.ghost.arguments"],null]],[1,"\\n            "],[13],[1,"\\n            "],[8,[32,6],null,[["@args"],[[30,4]]],null],[1,"\\n          "],[13],[1,"\\n"]],[]],null],[1,"\\n"],[41,[28,[30,0,["hasArgs"]],[[30,5]],null],[[[1,"          "],[10,0],[14,0,"block-debug-tooltip__section"],[12],[1,"\\n            "],[10,0],[14,0,"block-debug-tooltip__section-title"],[12],[1,"\\n              "],[1,[28,[32,4],["js.blocks.ghost.container_args"],null]],[1,"\\n            "],[13],[1,"\\n            "],[8,[32,6],null,[["@args"],[[30,5]]],null],[1,"\\n          "],[13],[1,"\\n"]],[]],null],[1,"\\n        "],[10,0],[14,0,"block-debug-tooltip__hint"],[12],[1,"\\n          "],[1,[30,0,["hintMessage"]]],[1,"\\n        "],[13],[1,"\\n      "],[13],[1,"\\n    "]],[]]]]],[1,"\\n\\n"],[41,[30,6,["length"]],[[[1,"    "],[10,0],[14,0,"block-debug-ghost__children"],[12],[1,"\\n"],[42,[28,[31,2],[[28,[31,2],[[30,6]],null]],null],null,[[[1,"        "],[8,[30,7,["Component"]],null,null,null],[1,"\\n"]],[7]],null],[1,"    "],[13],[1,"\\n"]],[]],null],[13]],["@blockName","@debugLocation","@conditions","@blockArgs","@containerArgs","@children","child"],["if","each","-track-array"]]`,moduleName:`(unknown template module)`,scope:()=>({DTooltip:j,hash:k,array:A,dIcon:D,i18n:C,ConditionsTree:z,ArgsTable:R}),isStrictMode:!0}),this)}},be=class extends E{get blockLabel(){let e=this.args.blockCount;return e===1?`1 block`:`${e} blocks`}get errorMessage(){let e=this.args.error?.message??`Unknown validation error`;return e=e.replace(/^\[Blocks\]\s*/i,``),e.trim()}get hasOutletArgs(){let e=this.args.outletArgs,t=e?.[s];return e!=null&&Object.keys(e).length>0||t!=null&&Object.keys(t).length>0}static{b(g({id:null,block:`[[[10,0],[15,0,[28,[32,0],["block-outlet-debug",[52,[30,1],"--validation-failed"]],null]],[15,"data-outlet-name",[30,2]],[12],[1,"\\n  "],[8,[32,1],null,[["@identifier","@interactive","@maxWidth","@placement","@triggers","@untriggers"],["block-outlet-info",true,400,"bottom-start",[28,[32,2],null,[["mobile","desktop"],[[28,[32,3],["click"],null],[28,[32,3],["click","hover"],null]]]],[28,[32,2],null,[["mobile","desktop"],[[28,[32,3],["click"],null],[28,[32,3],["click"],null]]]]]],[["trigger","content"],[[[[1,"\\n      "],[10,1],[15,0,[29,["block-outlet-debug__badge ",[52,[30,1],"--error"]]]],[12],[1,"\\n        "],[1,[28,[32,4],["cubes"],null]],[1,"\\n        "],[1,[30,2]],[1,"\\n      "],[13],[1,"\\n    "]],[]],[[[1,"\\n      "],[10,0],[14,0,"outlet-info__wrapper"],[12],[1,"\\n        "],[10,0],[15,0,[29,["outlet-info__heading\\n            ",[52,[30,1],"--error","--block-outlet"]]]],[12],[1,"\\n          "],[10,1],[14,0,"title"],[12],[1,"\\n            "],[1,[28,[32,4],["cubes"],null]],[1,"\\n            "],[1,[30,2]],[1,"\\n          "],[13],[1,"\\n"],[41,[30,1],[[[1,"            "],[10,1],[14,0,"outlet-info__status"],[12],[1,"ERROR"],[13],[1,"\\n"]],[]],null],[1,"          "],[10,3],[14,0,"github-link"],[15,6,[29,["https://github.com/search?q=repo%3Adiscourse%2Fdiscourse%20BlockOutlet%20@name=%22",[30,2],"%22&type=code"]]],[14,"rel","noopener noreferrer"],[14,"target","_blank"],[14,"title","Find on GitHub"],[12],[1,[28,[32,4],["fab-github"],null]],[13],[1,"\\n        "],[13],[1,"\\n        "],[10,0],[14,0,"outlet-info__content"],[12],[1,"\\n"],[41,[30,1],[[[1,"            "],[10,0],[14,0,"outlet-info__error"],[12],[1,"\\n              "],[10,0],[14,0,"outlet-info__section-title"],[12],[1,"Validation failed"],[13],[1,"\\n              "],[10,"pre"],[14,0,"outlet-info__error-message"],[12],[1,[30,0,["errorMessage"]]],[13],[1,"\\n            "],[13],[1,"\\n"]],[]],[[[41,[30,3],[[[1,"            "],[10,0],[14,0,"outlet-info__section"],[12],[1,"\\n              "],[10,0],[14,0,"outlet-info__section-title"],[12],[1,"Blocks Registered"],[13],[1,"\\n              "],[10,0],[14,0,"outlet-info__stat"],[12],[1,"\\n                "],[1,[28,[32,4],["cube"],null]],[1,"\\n                "],[10,1],[12],[1,[30,0,["blockLabel"]]],[13],[1,"\\n              "],[13],[1,"\\n            "],[13],[1,"\\n"]],[]],[[[1,"            "],[10,0],[14,0,"outlet-info__empty"],[12],[1,"\\n              No blocks registered for this outlet\\n            "],[13],[1,"\\n          "]],[]]]],[]]],[1,"\\n"],[41,[30,0,["hasOutletArgs"]],[[[1,"            "],[10,0],[14,0,"outlet-info__section"],[12],[1,"\\n              "],[10,0],[14,0,"outlet-info__section-title"],[12],[1,"Outlet Args"],[13],[1,"\\n              "],[8,[32,5],null,[["@args","@prefix"],[[30,4],"block outlet"]],null],[1,"\\n            "],[13],[1,"\\n"]],[]],null],[1,"        "],[13],[1,"\\n      "],[13],[1,"\\n    "]],[]]]]],[1,"\\n  "],[18,5,null],[1,"\\n"],[13]],["@error","@outletName","@blockCount","@outletArgs","&default"],["if","yield"]]`,moduleName:`(unknown template module)`,scope:()=>({dConcatClass:O,DTooltip:j,hash:k,array:A,dIcon:D,ArgsTable:R}),isStrictMode:!0}),this)}};function U(e){return(...t)=>{F.blockDebug&&e(...t)}}function xe(r,i,s,c,l,u,d=0){if(d>=20)return[];let f=[],p=/* @__PURE__ */ new Map;for(let m of r){let r=u(m.block);if(o(r)){let t=e.getCallback(a.BLOCK_DEBUG)?.({name:r.name,id:m.id,Component:null,args:m.args,containerArgs:m.containerArgs,conditions:m.conditions,conditionsPassed:!1,failureType:n.OPTIONAL_MISSING},{outletName:s});t?.Component&&f.push(t);continue}if(!r)continue;let h=t(r),g=h?.blockName||`unknown`,_=h?.isContainer??!1,v;if(_){let e=p.get(g)??0;p.set(g,e+1),v=`${s}/${g}${m.id?`(#${m.id})`:`[${e}]`}`}let y=null;_&&m.children?.length&&m.__failureType===n.NO_VISIBLE_CHILDREN&&(y=xe(m.children,i,v,c,l,u,d+1));let b=e.getCallback(a.BLOCK_DEBUG)?.({name:g,id:m.id,Component:null,args:m.args,containerArgs:m.containerArgs,conditions:m.conditions,conditionsPassed:!1,failureType:m.__failureType,failureReason:m.__failureReason,children:y},{outletName:s});b?.Component&&f.push(b)}return f}function Se(){e.setCallback(a.BLOCK_DEBUG,(e,t)=>{let n=F.blockVisualOverlay,r=F.blockGhostBlocks;if(!n&&!r)return e;let{name:i,id:a,Component:o,args:s,containerArgs:c,conditions:l,conditionsPassed:u,failureType:f,failureReason:m,children:h}=e,{outletName:g}=t,_=p();if(u===!1){if(!r)return e;let t={Component:d(ye,{blockName:i,blockId:a,debugLocation:g,blockArgs:s,containerArgs:c,conditions:l,failureType:f,failureReason:m,children:h},_),isGhost:!0,asGhost:()=>t};return t}return n?{Component:d(ve,{blockName:i,blockId:a,debugLocation:g,blockArgs:s,containerArgs:c,conditions:l,outletArgs:t.outletArgs,WrappedComponent:o},_)}:e}),e.setCallback(a.BLOCK_LOGGING,()=>F.blockDebug),e.setCallback(a.VISUAL_OVERLAY,()=>F.blockVisualOverlay),e.setCallback(a.GHOST_BLOCKS,()=>F.blockGhostBlocks),e.setCallback(a.OUTLET_INFO_COMPONENT,()=>F.blockOutletBoundaries?be:null),e.setCallback(a.CONDITION_LOG,U(e=>{H.logCondition(e)})),e.setCallback(a.COMBINATOR_LOG,U(e=>{H.updateCombinatorResult(e.conditionSpec,e.result)})),e.setCallback(a.CONDITION_RESULT,U(e=>{H.updateConditionResult(e.conditionSpec,e.result)})),e.setCallback(a.PARAM_GROUP_LOG,U(e=>{H.logParamGroup(e)})),e.setCallback(a.ROUTE_STATE_LOG,U(e=>{H.logRouteState(e)})),e.setCallback(a.OPTIONAL_MISSING_LOG,U((e,t,n)=>{H.logOptionalMissing(e,t,n)})),e.setCallback(a.START_GROUP,U((e,t,n)=>{H.startGroup(e,t,n)})),e.setCallback(a.END_GROUP,U(e=>{H.endGroup(e)})),e.setCallback(a.LOGGER_INTERFACE,()=>F.blockDebug?{logCondition:e=>H.logCondition(e),updateCombinatorResult:(e,t)=>H.updateCombinatorResult(e,t),updateConditionResult:(e,t)=>H.updateConditionResult(e,t),logParamGroup:e=>H.logParamGroup(e),logRouteState:e=>H.logRouteState(e)}:null),e.setCallback(a.GHOST_CHILDREN_CREATOR,xe)}const W=/* @__PURE__ */ new Set,G=/* @__PURE__ */ new Set;let K;function Ce(){K||(K=new PerformanceObserver(e=>{let t=[];for(let n of e.getEntries()){let e=Te(n.name);W.has(e)||(W.add(e),t.push(e))}t.length&&G.forEach(e=>e(t))}),K.observe({type:`resource`,buffered:!0}))}function we(e){return G.add(e),e([...W]),()=>G.delete(e)}function Te(e){return e.split(`?`)[0].split(`/`).pop()}const Ee=[/^topic-list-/,`before-topic-list-body`,`after-topic-status`,/^header-contents/,`after-header-panel`,/^bread-crumbs/,/^user-dropdown-notifications/,/^user-dropdown-button/,`after-breadcrumbs`];var De=class extends E{static shouldRender(){return F.pluginOutletDebug}static{S(this.prototype,`partOfWrapper`,[_])}#e=(x(this,`partOfWrapper`),void 0);get isBeforeOrAfter(){return this.isBefore||this.isAfter}get isBefore(){return this.args.outletName.includes(`__before`)}get isAfter(){return this.args.outletName.includes(`__after`)}get baseName(){return this.args.outletName.split(`__`)[0]}get displayName(){return this.partOfWrapper?this.baseName:this.args.outletName}get isWrapper(){return this.partOfWrapper&&!this.isBeforeOrAfter}get isHidden(){return this.isWrapper&&!this.isBeforeOrAfter}get showName(){return!Ee.some(e=>e.test?e.test(this.baseName):e===this.baseName)}get hasOutletArgs(){let e=this.args.outletArgs,t=e?.[s];return e!=null&&Object.keys(e).length>0||t!=null&&Object.keys(t).length>0}get hasAliases(){return this.args.aliases?.length>0}get isDeprecated(){return!!this.args.deprecated}get headingModifier(){return this.partOfWrapper?`--wrapper-outlet`:`--plugin-outlet`}checkIsWrapper(e){let t=e.parentElement;this.partOfWrapper=[this.baseName,`${this.baseName}__before`,`${this.baseName}__after`].every(e=>t.querySelector(`:scope > [data-outlet-name="${e}"]`))}static{T(this.prototype,`checkIsWrapper`,[h])}static{b(g({id:null,block:`[[[11,0],[16,0,[28,[32,0],["plugin-outlet-debug",[52,[30,0,["partOfWrapper"]],"--wrapper"],[52,[30,0,["isHidden"]],"hidden"]],null]],[16,"data-outlet-name",[30,1]],[4,[32,1],[[30,0,["checkIsWrapper"]]],null],[12],[1,"\\n  "],[8,[32,2],null,[["@identifier","@interactive","@maxWidth","@placement","@triggers","@untriggers"],["plugin-outlet-info",true,600,"bottom-start",[28,[32,3],null,[["mobile","desktop"],[[28,[32,4],["click"],null],[28,[32,4],["hover"],null]]]],[28,[32,3],null,[["mobile","desktop"],[[28,[32,4],["click"],null],[28,[32,4],["click"],null]]]]]],[["trigger","content"],[[[[1,"\\n      "],[10,1],[14,0,"plugin-outlet-debug__badge"],[12],[1,"\\n"],[41,[30,0,["partOfWrapper"]],[[[1,"          <"],[1,[52,[30,0,["isAfter"]],"/"]],[1,[52,[30,0,["showName"]],[30,0,["displayName"]]]],[1,">\\n"]],[]],[[[1,"          "],[1,[28,[32,5],["plug"],null]],[1,"\\n          "],[1,[52,[30,0,["showName"]],[30,0,["displayName"]]]],[1,"\\n"]],[]]],[1,"      "],[13],[1,"\\n    "]],[]],[[[1,"\\n      "],[10,0],[14,0,"outlet-info__wrapper"],[12],[1,"\\n        "],[10,0],[15,0,[28,[32,0],["outlet-info__heading",[30,0,["headingModifier"]]],null]],[12],[1,"\\n          "],[10,1],[14,0,"title"],[12],[1,"\\n            "],[1,[28,[32,5],["plug"],null]],[1,"\\n            "],[1,[30,0,["displayName"]]],[1,"\\n"],[41,[30,0,["partOfWrapper"]],[[[1,"              "],[1,[28,[32,6],["js.dev_tools.plugin_outlet_debug.wrapper"],null]],[1,"\\n"]],[]],null],[1,"          "],[13],[1,"\\n          "],[10,3],[14,0,"github-link"],[15,6,[29,["https://github.com/search?q=repo%3Adiscourse%2Fdiscourse%20@name=%22",[30,0,["displayName"]],"%22&type=code"]]],[14,"rel","noopener noreferrer"],[14,"target","_blank"],[15,"title",[28,[32,6],["js.dev_tools.plugin_outlet_debug.find_on_github"],null]],[12],[1,[28,[32,5],["fab-github"],null]],[13],[1,"\\n        "],[13],[1,"\\n        "],[10,0],[14,0,"outlet-info__content"],[12],[1,"\\n"],[41,[30,0,["isDeprecated"]],[[[1,"            "],[10,0],[14,0,"outlet-info__deprecation-banner"],[12],[1,"\\n              "],[1,[28,[32,5],["triangle-exclamation"],null]],[1,"\\n              "],[10,1],[12],[1,"\\n                "],[1,[28,[32,7],[[30,2,["message"]],[28,[32,6],["js.dev_tools.plugin_outlet_debug.deprecated_outlet"],null]],null]],[1,"\\n"],[41,[30,2,["since"]],[[[1,"                  "],[10,1],[14,0,"outlet-info__since"],[12],[1,"\\n                    "],[1,[28,[32,6],["js.dev_tools.plugin_outlet_debug.since"],[["version"],[[30,2,["since"]]]]]],[1,"\\n                  "],[13],[1,"\\n"]],[]],null],[1,"              "],[13],[1,"\\n            "],[13],[1,"\\n"]],[]],null],[1,"\\n"],[41,[30,0,["hasAliases"]],[[[1,"            "],[10,0],[14,0,"outlet-info__section"],[12],[1,"\\n              "],[10,0],[14,0,"outlet-info__section-title"],[12],[1,"\\n                "],[1,[28,[32,6],["js.dev_tools.plugin_outlet_debug.aliases"],null]],[1,"\\n              "],[13],[1,"\\n              "],[10,"ul"],[14,0,"outlet-info__aliases"],[12],[1,"\\n"],[42,[28,[31,2],[[28,[31,2],[[30,3]],null]],null],null,[[[1,"                  "],[10,"li"],[14,0,"outlet-info__alias"],[12],[1,"\\n                    "],[10,"code"],[12],[1,[30,4,["name"]]],[13],[1,"\\n"],[41,[30,4,["deprecated"]],[[[1,"                      "],[10,1],[14,0,"outlet-info__alias-deprecated"],[12],[1,"\\n                        "],[1,[28,[32,5],["triangle-exclamation"],null]],[1,"\\n                        "],[1,[28,[32,6],["js.dev_tools.plugin_outlet_debug.deprecated"],null]],[1,"\\n"],[41,[30,4,["since"]],[[[1,"                          "],[1,[28,[32,6],["js.dev_tools.plugin_outlet_debug.since"],[["version"],[[30,4,["since"]]]]]],[1,"\\n"]],[]],null],[1,"                      "],[13],[1,"\\n"]],[]],null],[1,"                  "],[13],[1,"\\n"]],[4]],null],[1,"              "],[13],[1,"\\n            "],[13],[1,"\\n"]],[]],null],[1,"\\n"],[41,[30,0,["hasOutletArgs"]],[[[1,"            "],[10,0],[14,0,"outlet-info__section"],[12],[1,"\\n              "],[10,0],[14,0,"outlet-info__section-title"],[12],[1,"\\n                "],[1,[28,[32,6],["js.dev_tools.plugin_outlet_debug.outlet_args"],null]],[1,"\\n              "],[13],[1,"\\n              "],[8,[32,8],null,[["@args","@prefix"],[[30,5],"plugin outlet"]],null],[1,"\\n            "],[13],[1,"\\n"]],[]],[[[1,"            "],[10,0],[14,0,"outlet-info__empty"],[12],[1,"\\n              "],[1,[28,[32,6],["js.dev_tools.plugin_outlet_debug.no_outlet_args"],null]],[1,"\\n            "],[13],[1,"\\n"]],[]]],[1,"        "],[13],[1,"\\n      "],[13],[1,"\\n    "]],[]]]]],[1,"\\n"],[13],[1,"\\n"],[18,6,null]],["@outletName","@deprecated","@aliases","alias","@outletArgs","&default"],["if","each","-track-array","yield"]]`,moduleName:`(unknown template module)`,scope:()=>({dConcatClass:O,didInsert:de,DTooltip:j,hash:k,array:A,dIcon:D,i18n:C,__keyword__or:te,ArgsTable:R}),isStrictMode:!0}),this)}};const Oe=[`home-logo-wrapper`];function ke(){c(!0),l((e,t,{outletArgs:n,aliases:r,deprecated:i}={})=>(t||=[],F.pluginOutletDebug?(Oe.includes(e)&&(t=[]),[{componentClass:d(De,{outletName:e,outletArgs:n,aliases:r,deprecated:i},p())},...t]):t))}var Ae=class extends E{get isActive(){return F.blockDebug||F.blockVisualOverlay||F.blockGhostBlocks||F.blockOutletBoundaries}toggleOutletBoundaries(e){F.blockOutletBoundaries=e.target.checked}static{T(this.prototype,`toggleOutletBoundaries`,[h])}toggleVisualOverlay(e){F.blockVisualOverlay=e.target.checked}static{T(this.prototype,`toggleVisualOverlay`,[h])}toggleGhostBlocks(e){F.blockGhostBlocks=e.target.checked}static{T(this.prototype,`toggleGhostBlocks`,[h])}toggleConditionDebugging(e){F.blockDebug=e.target.checked}static{T(this.prototype,`toggleConditionDebugging`,[h])}static{b(g({id:null,block:`[[[8,[32,0],null,[["@identifier","@modalForMobile","@title","@triggerClass","@triggerComponent"],["block-debug-menu",false,[28,[32,1],["dev_tools.toggle_block_debug"],null],[28,[32,2],["toggle-blocks",[52,[30,0,["isActive"]],"--active"]],null],[28,[32,3],["button"],null]]],[["trigger","content"],[[[[1,"\\n    "],[1,[28,[32,4],["cubes"],null]],[1,"\\n  "]],[]],[[[1,"\\n    "],[10,0],[14,0,"block-debug-menu"],[12],[1,"\\n      "],[10,"label"],[12],[1,"\\n        "],[11,"input"],[16,"checked",[32,5,["blockOutletBoundaries"]]],[24,4,"checkbox"],[4,[32,6],["change",[30,0,["toggleOutletBoundaries"]]],null],[12],[13],[1,"\\n        "],[1,[28,[32,1],["dev_tools.block_debug.outlet_boundaries"],null]],[1,"\\n      "],[13],[1,"\\n      "],[10,"label"],[12],[1,"\\n        "],[11,"input"],[16,"checked",[32,5,["blockVisualOverlay"]]],[24,4,"checkbox"],[4,[32,6],["change",[30,0,["toggleVisualOverlay"]]],null],[12],[13],[1,"\\n        "],[1,[28,[32,1],["dev_tools.block_debug.visual_overlay"],null]],[1,"\\n      "],[13],[1,"\\n      "],[10,"label"],[12],[1,"\\n        "],[11,"input"],[16,"checked",[32,5,["blockGhostBlocks"]]],[24,4,"checkbox"],[4,[32,6],["change",[30,0,["toggleGhostBlocks"]]],null],[12],[13],[1,"\\n        "],[1,[28,[32,1],["dev_tools.block_debug.ghost_blocks"],null]],[1,"\\n      "],[13],[1,"\\n      "],[10,"label"],[12],[1,"\\n        "],[11,"input"],[16,"checked",[32,5,["blockDebug"]]],[24,4,"checkbox"],[4,[32,6],["change",[30,0,["toggleConditionDebugging"]]],null],[12],[13],[1,"\\n        "],[1,[28,[32,1],["dev_tools.block_debug.condition_debugging"],null]],[1,"\\n      "],[13],[1,"\\n    "],[13],[1,"\\n  "]],[]]]]]],[],["if"]]`,moduleName:`(unknown template module)`,scope:()=>({DMenu:ce,i18n:C,dConcatClass:O,dElement:ne,dIcon:D,devToolsState:F,on:v}),isStrictMode:!0}),this)}};const q=document.createElement(`style`);q.innerHTML=`/* Held at the height it is allowed anyway, so expanding a card scrolls the body
   rather than resizing the modal. 80vh is what \`--modal-max-height\` defaults to. */
.bundle-analyzer-modal {
  --modal-min-height: 80vh;
}
.bundle-analyzer-modal .d-modal__container {
  width: min(1200px, 92vw);
  max-width: 92vw;
}
/* Hard to miss on purpose: it is all that stands between a reader and numbers
   that look authoritative and are not. */
.bundle-analyzer-modal .ba-warning {
  padding: 2rem 1.5rem;
  text-align: center;
}
.bundle-analyzer-modal .ba-warning h2 {
  margin: 0 0 0.5em;
}
.bundle-analyzer-modal .ba-warning p {
  max-width: 34em;
  margin: 0 auto 1.5em;
  color: var(--primary-high);
}

.bundle-analyzer {
  --ba-bg: var(--secondary);
  --ba-panel: var(--primary-very-low);
  --ba-panel2: var(--primary-low);
  --ba-border: var(--primary-low);
  --ba-text: var(--primary);
  --ba-muted: var(--primary-medium);
  --ba-accent: var(--tertiary);
  --ba-good: var(--success);
  --ba-bar: var(--primary-low);

  background: var(--ba-bg);
  color: var(--ba-text);
  font-size: 0.8125em;
  line-height: 1.5;
}

.bundle-analyzer * {
  box-sizing: border-box;
}
.bundle-analyzer code {
  color: var(--ba-good);
}
.bundle-analyzer .ba-header {
  margin-bottom: 16px;
}
.bundle-analyzer .ba-sub {
  color: var(--ba-muted);
  font-size: 12px;
}
.bundle-analyzer .ba-hint {
  color: var(--ba-muted);
  font-size: 12px;
  margin: 10px 0 12px;
}

.bundle-analyzer .ba-note {
  color: var(--ba-muted);
  font-size: 11px;
  margin: 2px 0 6px;
}

/* The filter takes the slack so the scope and the switch sit at the right edge,
   and the select is full width by default, which in a flex row is all of it. */
.bundle-analyzer .ba-toolbar .filter-input-container {
  flex: 1;
}
.bundle-analyzer .ba-toolbar .d-native-select {
  width: auto;
}
.bundle-analyzer .ba-toolbar {
  display: flex;
  gap: 12px;
  align-items: center;
  margin-bottom: 12px;
  flex-wrap: wrap;
}
.bundle-analyzer .ba-row {
  border: 1px solid var(--ba-border);
  border-radius: 8px;
  margin-bottom: 6px;
  background: var(--ba-panel);
  overflow: hidden;
}
.bundle-analyzer .ba-row > .ba-head {
  appearance: none;
  border: 0;
  margin: 0;
  width: 100%;
  text-align: left;
  font: inherit;
  color: inherit;
  background: var(--ba-panel);
  display: grid;
  grid-template-columns: 1fr 130px 130px;
  gap: 8px;
  align-items: center;
  padding: 9px 12px;
  cursor: pointer;
}
.bundle-analyzer .ba-row > .ba-head:hover {
  background: var(--ba-panel2);
}
.bundle-analyzer .ba-name {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.bundle-analyzer .ba-label {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.bundle-analyzer .ba-label.root {
  color: var(--ba-muted);
  font-style: italic;
}
.bundle-analyzer .ba-tw {
  color: var(--ba-muted);
  width: 12px;
  display: inline-block;
  transition: transform 0.1s;
  flex: none;
}
.bundle-analyzer .ba-row.open > .ba-head .ba-tw {
  transform: rotate(90deg);
}
.bundle-analyzer .ba-num {
  text-align: right;
  font-variant-numeric: tabular-nums;
}
.bundle-analyzer .ba-num.muted {
  color: var(--ba-muted);
}
.bundle-analyzer .ba-body {
  padding: 0 12px 12px 32px;
}

.bundle-analyzer .ba-badge {
  font-size: 10px;
  padding: 1px 6px;
  border-radius: 4px;
  background: var(--ba-bar);
  color: var(--ba-text);
  flex: none;
}
.bundle-analyzer .ba-badge.add {
  background: var(--highlight-low);
  color: var(--primary);
}
.bundle-analyzer .ba-badge.route {
  background: var(--success-low);
  color: var(--success);
}

.bundle-analyzer .ba-bar {
  height: 4px;
  background: var(--ba-bar);
  border-radius: 2px;
  margin-top: 4px;
}
.bundle-analyzer .ba-bar > span {
  display: block;
  height: 100%;
  background: var(--ba-accent);
  border-radius: 2px;
}
.bundle-analyzer .ba-mod {
  display: grid;
  grid-template-columns: 1fr 90px;
  gap: 8px;
  padding: 3px 0;
  border-bottom: 1px solid var(--ba-border);
  color: var(--ba-muted);
}
.bundle-analyzer .ba-mname {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--ba-text);
}
.bundle-analyzer .ba-sites {
  margin: 4px 0 10px;
}
.bundle-analyzer .ba-site {
  color: var(--ba-muted);
  padding: 2px 0;
}
.bundle-analyzer .ba-sub-list {
  margin-top: 8px;
}
.bundle-analyzer .ba-pill,
.bundle-analyzer .pill {
  font-size: 11px;
  color: var(--ba-muted);
}
.bundle-analyzer .ba-empty {
  color: var(--ba-muted);
  padding: 12px;
}

.bundle-analyzer .ba-loaded-dot {
  color: var(--ba-good);
  font-size: 9px;
  line-height: 1;
  flex: none;
}
.bundle-analyzer .ba-row.loaded {
  border-color: color-mix(in srgb, var(--ba-good) 45%, var(--ba-border));
}
.bundle-analyzer .ba-row.loaded > .ba-head {
  box-shadow: inset 3px 0 0 var(--ba-good);
}
`,q.dataset.rolldownModuleId=`app/static/dev-tools/bundle-analyzer/styles.css`,document.head.append(q);var je=class{loaded=null;view=null;get chunkCount(){return Object.keys(this.chunks).filter(e=>this.includes(e)).length}static{T(this.prototype,`chunkCount`,[M])}get loadedTotals(){return this.totals(Object.keys(this.chunks).filter(e=>this.loaded?.has(e)))}static{T(this.prototype,`loadedTotals`,[M])}includes(e){return!this.view?.onlyLoaded||!!this.loaded?.has(e)}brotliOf(e){return this.chunks[e]?.brotliSize??void 0}totals(e){let t=0,n=0,r=0,i=!0;for(let a of e){if(!this.includes(a))continue;t++,n+=this.chunks[a].rawSize;let e=this.brotliOf(a);e==null?i=!1:r+=e}return{files:t,raw:n,brotli:r,brotliReady:i}}};function Me(e){return e.replace(/^assets\/js\//,``)}function J(e){return e?e.name&&e.name!==Ne?e.name:Me(e.file).replace(/\.digested\.js$/,``):``}const Ne=`chunk`;function Pe(e){let t=(e?.facadeModuleId||``).match(/-embroider-route-entrypoint\.js:route=(.+)$/);return t?t[1]:null}function Y(e){return e>=1048576?(e/1048576).toFixed(2)+` MB`:e>=1024?(e/1024).toFixed(1)+` KB`:e+` B`}function Fe(e){return e==null?`—`:Y(e)}function X(e){return Fe(e.brotliReady?e.brotli:null)}function Ie(e,t){return y(`width:${Math.max(2,e/t*100)}%`)}function Z(e,t){return!t||e.toLowerCase().includes(t)}var Le=class extends je{#e=/* @__PURE__ */ new Map;#t=/* @__PURE__ */ new Map;#n=null;#r=/* @__PURE__ */ new Map;#i=null;constructor(e){super(),this.chunks=e.chunks,this.entrypoints=e.entrypoints,this.dynamicEntrypoints=e.dynamicEntrypoints,this.usedByEntries=this.#o()}staticClosure(e){let t=this.#e.get(e);return t||(t=/* @__PURE__ */ new Set,this.#a(e,t),this.#e.set(e,t)),t}chunkMatches(e,t){if(!t)return!0;if(this.#n!==t&&(this.#n=t,this.#t.clear()),!this.#t.has(e)){let n=this.chunks[e];this.#t.set(e,!!n&&(Z(e,t)||Z(n.name,t)||n.modules.some(e=>Z(e.id,t))))}return this.#t.get(e)}visibleClosure(e){if(!this.view?.onlyLoaded)return this.staticClosure(e);let t=this.loaded?.files.size??0;return this.#i!==t&&(this.#i=t,this.#r.clear()),this.#r.has(e)||this.#r.set(e,new Set([...this.staticClosure(e)].filter(e=>this.includes(e)))),this.#r.get(e)}cardVisible(e,t,n=null){let r=this.visibleClosure(e),i=n?[...r].filter(e=>!n.has(e)):[...r];return i.length===0?!1:!t||i.some(e=>this.chunkMatches(e,t))}sortSize(e){let t=this.chunks[e];return t?this.brotliOf(e)??t.rawSize:0}#a(e,t){if(!t.has(e)&&this.chunks[e]){t.add(e);for(let n of this.chunks[e].imports)this.#a(n,t)}}#o(){let e={};for(let t of Object.keys(this.chunks))e[t]=[];for(let t of[...this.entrypoints,...this.dynamicEntrypoints])for(let n of this.staticClosure(t))e[n]&&!e[n].includes(t)&&e[n].push(t);return e}},Re=class{static{S(this.prototype,`files`,[_],function(){return/* @__PURE__ */ new Set})}#e=(x(this,`files`),void 0);constructor(e){this.byBasename=/* @__PURE__ */ new Map;for(let t of Object.keys(e))this.byBasename.set(Te(t),t);this.unsubscribe=we(e=>this.#t(e))}has(e){return this.files.has(e)}teardown(){this.unsubscribe()}#t(e){let t=e.map(e=>this.byBasename.get(e)).filter(e=>e&&!this.files.has(e));t.length&&(this.files=/* @__PURE__ */ new Set([...this.files,...t]))}},ze=class extends je{#e=/* @__PURE__ */ new Map;constructor(e){super(),this.plugins=e.plugins,this.chunks=Object.fromEntries(e.plugins.flatMap(e=>Object.entries(e.chunks)))}graphFor(e){let t=this.#e.get(e.plugin);return t||(t=new Le({chunks:e.chunks,entrypoints:Object.values(e.entrypoints),dynamicEntrypoints:[...Be(e).keys()]}),t.loaded=this.loaded,t.view=this.view,this.#e.set(e.plugin,t)),t}totalsFor(e){return this.totals(Object.keys(e.chunks))}};function Be(e){let t=/* @__PURE__ */ new Map;for(let[n,r]of Object.entries(e.routeBundles))for(let{url:e,fileName:i}of r)t.has(i)||t.set(i,{entry:n,urls:[]}),t.get(i).urls.push(e);return t}var Ve=class{static{S(this.prototype,`onlyLoaded`,[_],function(){return!0})}#e=(x(this,`onlyLoaded`),void 0);toggle(){this.onlyLoaded=!this.onlyLoaded}static{T(this.prototype,`toggle`,[h])}},He=b(g({id:null,block:`[[[10,0],[14,0,"ba-toolbar"],[12],[1,"\\n  "],[8,[32,0],[[16,"placeholder",[30,1]]],[["@filterAction","@icons","@value"],[[30,2],[28,[32,1],null,[["left"],["magnifying-glass"]]],[30,3]]],null],[1,"\\n  "],[8,[32,2],null,[["@includeNone","@onChange","@value"],[false,[30,4],[30,5]]],[["default"],[[[[1,"\\n    "],[8,[30,6,["Option"]],null,[["@value"],["all"]],[["default"],[[[[1,"Core and plugins"]],[]]]]],[1,"\\n    "],[8,[30,6,["Option"]],null,[["@value"],["core"]],[["default"],[[[[1,"Core only"]],[]]]]],[1,"\\n    "],[8,[30,6,["Option"]],null,[["@value"],["plugins"]],[["default"],[[[[1,"Plugins only"]],[]]]]],[1,"\\n  "]],[6]]]]],[1,"\\n  "],[8,[32,3],[[4,[32,4],["click",[30,7,["toggle"]]],null]],[["@state","@translatedLabel"],[[30,7,["onlyLoaded"]],"Only show loaded chunks"]],null],[1,"\\n"],[13]],["@placeholder","@onFilter","@filter","@onScope","@scope","select","@view"],[]]`,moduleName:`(unknown template module)`,scope:()=>({DFilterInput:oe,hash:k,DNativeSelect:le,DToggleSwitch:se,on:v}),isStrictMode:!0}),re()),Q=class{static{S(this.prototype,`choice`,[_],function(){return null})}#e=(x(this,`choice`),void 0);static{S(this.prototype,`choiceFilter`,[_],function(){return``})}#t=(x(this,`choiceFilter`),void 0);toggle=()=>{this.choice=!this.expanded,this.choiceFilter=this.#r()};#n;#r;constructor({defaultTo:e,filter:t}){this.#n=e,this.#r=t}get expanded(){return this.choice!==null&&this.choiceFilter===this.#r()?this.choice:this.#n()}},$=b(g({id:null,block:`[[[10,0],[15,0,[28,[32,0],["ba-row",[52,[30,1],"open"],[52,[30,2],"loaded"]],null]],[12],[1,"\\n  "],[11,"button"],[16,"aria-expanded",[52,[30,1],"true","false"]],[24,0,"ba-head"],[24,4,"button"],[4,[32,1],["click",[30,3]],null],[12],[1,"\\n    "],[10,1],[14,0,"ba-name"],[12],[1,"\\n      "],[1,[28,[32,2],["caret-right"],[["class"],["ba-tw"]]]],[1,"\\n"],[41,[30,2],[[[1,"        "],[10,1],[14,0,"ba-loaded-dot"],[14,"title","Loaded in this browser session"],[12],[1,"●"],[13],[1,"\\n"]],[]],null],[1,"      "],[18,4,null],[1,"\\n    "],[13],[1,"\\n    "],[18,5,null],[1,"\\n  "],[13],[1,"\\n"],[41,[30,1],[[[1,"    "],[10,0],[14,0,"ba-body"],[12],[18,6,null],[13],[1,"\\n"]],[]],null],[13]],["@expanded","@loaded","@toggle","&name","&numbers","&body"],["if","yield"]]`,moduleName:`(unknown template module)`,scope:()=>({dConcatClass:O,on:v,dIcon:D}),isStrictMode:!0}),re()),Ue=class extends E{expansion=new Q({defaultTo:()=>!!this.args.filter&&this.visibleModules.length>0,filter:()=>this.args.filter??``});get chunk(){return this.args.analysis.chunks[this.args.file]}get route(){return Pe(this.chunk)}get isLoaded(){return this.args.loaded?.has(this.args.file)}get label(){return J(this.chunk)}get fileName(){return Me(this.args.file)}get usedBy(){return this.args.analysis.usedByEntries[this.args.file]||[]}get usedByLabel(){return this.usedBy.length?this.usedBy.map(e=>J(this.args.analysis.chunks[e])).join(`, `):`—`}get maxModule(){return this.chunk.modules.length?this.chunk.modules[0].renderedLength:1}get visibleModules(){return this.chunk.modules.filter(e=>Z(e.id,this.args.filter))}static{T(this.prototype,`visibleModules`,[M])}get brotliLabel(){return Fe(this.args.analysis.brotliOf(this.args.file))}static{b(g({id:null,block:`[[[8,[32,0],null,[["@expanded","@loaded","@toggle"],[[30,0,["expansion","expanded"]],[30,0,["isLoaded"]],[30,0,["expansion","toggle"]]]],[["name","numbers","body"],[[[[1,"\\n"],[41,[51,[30,1]],[[[41,[30,0,["chunk","isEntry"]],[[[1,"        "],[10,1],[14,0,"ba-badge"],[12],[1,"entry"],[13],[1,"\\n"]],[]],null],[41,[30,0,["route"]],[[[1,"        "],[10,1],[14,0,"ba-badge route"],[12],[1,"route: "],[1,[30,0,["route"]]],[13],[1,"\\n"]],[]],[[[41,[30,0,["chunk","isDynamicEntry"]],[[[1,"        "],[10,1],[14,0,"ba-badge"],[12],[1,"dynamic"],[13],[1,"\\n      "]],[]],null]],[]]],[41,[30,2],[[[1,"        "],[10,1],[14,0,"ba-badge add"],[12],[1,"added"],[13],[1,"\\n"]],[]],null]],[]],null],[41,[30,1],[[[1,"      "],[10,1],[14,0,"ba-label root"],[12],[1,"entrypoint chunk"],[13],[1,"\\n"]],[]],[[[1,"      "],[10,1],[14,0,"ba-label"],[15,"title",[30,3]],[12],[1,"\\n        "],[1,[30,0,["label"]]],[1,"\\n        "],[10,1],[14,0,"ba-pill"],[12],[1,"·\\n          "],[1,[30,0,["chunk","modules","length"]]],[1,"\\n          modules"],[13],[1,"\\n      "],[13],[1,"\\n"]],[]]],[1,"  "]],[]],[[[1,"\\n    "],[10,1],[14,0,"ba-num"],[12],[1,[30,0,["brotliLabel"]]],[1,"\\n      "],[10,1],[14,0,"ba-pill"],[12],[1,"br"],[13],[13],[1,"\\n    "],[10,1],[14,0,"ba-num muted"],[12],[1,[28,[32,1],[[30,0,["chunk","rawSize"]]],null]],[1,"\\n      "],[10,1],[14,0,"ba-pill"],[12],[1,"raw"],[13],[13],[1,"\\n  "]],[]],[[[1,"\\n    "],[10,0],[14,0,"ba-site"],[12],[1,"file\\n      "],[10,"code"],[12],[1,[30,0,["fileName"]]],[13],[1,"\\n    "],[13],[1,"\\n    "],[10,0],[14,0,"ba-note"],[12],[1,"\\n      Used by\\n      "],[1,[30,0,["usedByLabel"]]],[1,"\\n    "],[13],[1,"\\n    "],[10,0],[14,0,"ba-note"],[12],[1,"\\n      Source bytes, before minifying.\\n    "],[13],[1,"\\n"],[42,[28,[31,3],[[28,[31,3],[[30,0,["visibleModules"]]],null]],null],null,[[[1,"      "],[10,0],[14,0,"ba-mod"],[15,"title",[30,4,["id"]]],[12],[1,"\\n        "],[10,0],[12],[1,"\\n          "],[10,0],[14,0,"ba-mname"],[12],[1,[30,4,["id"]]],[13],[1,"\\n          "],[10,0],[14,0,"ba-bar"],[12],[1,"\\n            "],[10,1],[15,5,[28,[32,2],[[30,4,["renderedLength"]],[30,0,["maxModule"]]],null]],[12],[13],[1,"\\n          "],[13],[1,"\\n        "],[13],[1,"\\n        "],[10,0],[14,0,"ba-num"],[12],[1,[28,[32,1],[[30,4,["renderedLength"]]],null]],[13],[1,"\\n      "],[13],[1,"\\n"]],[4]],null],[1,"  "]],[]]]]]],["@root","@added","@file","m"],["unless","if","each","-track-array"]]`,moduleName:`(unknown template module)`,scope:()=>({Row:$,fmt:Y,barWidth:Ie}),isStrictMode:!0}),this)}},We=class extends E{expansion=new Q({defaultTo:()=>!!this.args.filter,filter:()=>this.args.filter??``});get analysis(){return this.args.analysis}get chunk(){return this.analysis.chunks[this.args.file]}get route(){return Pe(this.chunk)}get loadedOnDemand(){return!this.chunk.isEntry}get isLoaded(){return this.args.loaded?.has(this.args.file)}get markAdded(){return!this.args.baseline}get label(){return J(this.chunk)}get rootVisible(){return this.analysis.includes(this.args.file)}static{T(this.prototype,`rootVisible`,[M])}get loadSet(){return this.analysis.visibleClosure(this.args.file)}static{T(this.prototype,`loadSet`,[M])}get added(){return this.args.baseline?[...this.loadSet]:[...this.loadSet].filter(e=>!this.args.baselineClosure.has(e))}static{T(this.prototype,`added`,[M])}get shownTotals(){return this.analysis.totals(this.added)}static{T(this.prototype,`shownTotals`,[M])}get prefix(){return this.args.baseline?``:`+`}get shownBrotli(){return X(this.shownTotals)}get sites(){return this.args.urls?this.args.urls.map(e=>({lead:`loaded on`,label:e})):this.chunk.isEntry?[]:(this.chunk.importSites??[]).map(e=>({lead:`imported by`,label:e}))}get addedSorted(){return this.added.filter(e=>e!==this.args.file).filter(e=>this.analysis.chunkMatches(e,this.args.filter)).sort((e,t)=>this.analysis.sortSize(t)-this.analysis.sortSize(e))}static{T(this.prototype,`addedSorted`,[M])}static{b(g({id:null,block:`[[[8,[32,0],null,[["@expanded","@loaded","@toggle"],[[30,0,["expansion","expanded"]],[30,0,["isLoaded"]],[30,0,["expansion","toggle"]]]],[["name","numbers","body"],[[[[1,"\\n"],[41,[30,1],[[[1,"      "],[10,1],[14,0,"ba-badge"],[12],[1,"baseline"],[13],[1,"\\n"]],[]],[[[41,[30,0,["route"]],[[[1,"      "],[10,1],[14,0,"ba-badge route"],[12],[1,"route: "],[1,[30,0,["route"]]],[13],[1,"\\n"]],[]],[[[41,[30,0,["loadedOnDemand"]],[[[1,"      "],[10,1],[14,0,"ba-badge"],[12],[1,"dynamic"],[13],[1,"\\n"]],[]],[[[1,"      "],[10,1],[14,0,"ba-badge"],[12],[1,"entry"],[13],[1,"\\n    "]],[]]]],[]]]],[]]],[1,"    "],[10,1],[14,0,"ba-label"],[15,"title",[52,[30,0,["chunk","facadeModuleId"]],[30,0,["chunk","facadeModuleId"]],[30,2]]],[12],[1,[30,0,["label"]]],[13],[1,"\\n  "]],[]],[[[1,"\\n    "],[10,1],[14,0,"ba-num"],[12],[10,"b"],[12],[1,[30,0,["prefix"]]],[1,[30,0,["shownBrotli"]]],[13],[1,"\\n      "],[10,1],[14,0,"ba-pill"],[12],[1,"br"],[13],[13],[1,"\\n    "],[10,1],[14,0,"ba-num muted"],[12],[1,[30,0,["prefix"]]],[1,[28,[32,1],[[30,0,["shownTotals","raw"]]],null]],[1,"\\n      "],[10,1],[14,0,"ba-pill"],[12],[1,"raw"],[13],[13],[1,"\\n  "]],[]],[[[1,"\\n    "],[10,0],[14,0,"ba-sites"],[12],[1,"\\n"],[42,[28,[31,2],[[28,[31,2],[[30,0,["sites"]]],null]],null],null,[[[1,"        "],[10,0],[14,0,"ba-site"],[12],[1,[30,3,["lead"]]],[1,"\\n          "],[10,"code"],[12],[1,[30,3,["label"]]],[13],[1,"\\n        "],[13],[1,"\\n"]],[3]],[[[1,"        "],[10,0],[14,0,"ba-site pill"],[12],[1,"\\n"],[41,[30,0,["loadedOnDemand"]],[[[1,"            no import site found\\n"]],[]],[[[1,"            loaded as a top-level entrypoint\\n"]],[]]],[1,"        "],[13],[1,"\\n"]],[]]],[1,"    "],[13],[1,"\\n    "],[10,0],[14,0,"ba-note"],[12],[1,"\\n"],[41,[30,1],[[[1,"        "],[10,"b"],[12],[1,[30,0,["loadSet","size"]]],[13],[1,"\\n        files\\n"]],[]],[[[1,"        "],[10,"b"],[12],[1,[30,0,["added","length"]]],[13],[1,"\\n        new files,\\n        "],[1,[30,0,["loadSet","size"]]],[1,"\\n        in its subtree\\n"]],[]]],[1,"    "],[13],[1,"\\n    "],[10,0],[14,0,"ba-sub-list"],[12],[1,"\\n"],[41,[30,0,["rootVisible"]],[[[1,"        "],[8,[32,2],null,[["@analysis","@file","@filter","@loaded","@root"],[[30,4],[30,2],[30,5],[30,6],true]],null],[1,"\\n"]],[]],null],[42,[28,[31,2],[[28,[31,2],[[30,0,["addedSorted"]]],null]],null],null,[[[1,"        "],[8,[32,2],null,[["@added","@analysis","@file","@filter","@loaded"],[[30,0,["markAdded"]],[30,4],[30,7],[30,5],[30,6]]],null],[1,"\\n"]],[7]],null],[1,"    "],[13],[1,"\\n  "]],[]]]]]],["@baseline","@file","site","@analysis","@filter","@loaded","f"],["if","each","-track-array"]]`,moduleName:`(unknown template module)`,scope:()=>({Row:$,fmt:Y,ChunkRow:Ue}),isStrictMode:!0}),this)}},Ge=class extends E{expansion=new Q({defaultTo:()=>!!this.args.filter,filter:()=>this.args.filter??``});get analysis(){return this.args.analysis}get plugin(){return this.args.plugin}get graph(){return this.analysis.graphFor(this.plugin)}get isLoaded(){return Object.keys(this.plugin.chunks).some(e=>this.args.loaded?.has(e))}get totals(){return this.analysis.totalsFor(this.plugin)}get baselineFile(){let{entrypoints:e}=this.plugin;return e.main??Object.values(e)[0]}get baselineClosure(){return this.graph.staticClosure(this.baselineFile)}static{T(this.prototype,`baselineClosure`,[M])}get entrypoints(){let e=this.baselineFile;return[e,...Object.values(this.plugin.entrypoints).filter(t=>t!==e)].filter(t=>t&&this.graph.cardVisible(t,this.args.filter,t===e?null:this.baselineClosure))}static{T(this.prototype,`entrypoints`,[M])}get routeBundles(){return[...Be(this.plugin)].map(([e,{entry:t,urls:n}])=>({file:e,urls:n,base:this.graph.staticClosure(this.plugin.entrypoints[t])})).filter(e=>this.graph.cardVisible(e.file,this.args.filter,e.base)||!!this.args.filter&&this.graph.visibleClosure(e.file).size>0&&e.urls.some(e=>Z(e,this.args.filter))).sort((e,t)=>this.graph.sortSize(t.file)-this.graph.sortSize(e.file))}static{T(this.prototype,`routeBundles`,[M])}static{b(g({id:null,block:`[[[8,[32,0],null,[["@expanded","@loaded","@toggle"],[[30,0,["expansion","expanded"]],[30,0,["isLoaded"]],[30,0,["expansion","toggle"]]]],[["name","numbers","body"],[[[[1,"\\n    "],[10,1],[14,0,"ba-badge"],[12],[1,"plugin"],[13],[1,"\\n    "],[10,1],[14,0,"ba-label"],[12],[1,[30,0,["plugin","plugin"]]],[13],[1,"\\n  "]],[]],[[[1,"\\n    "],[10,1],[14,0,"ba-num"],[12],[10,"b"],[12],[1,[28,[32,1],[[30,0,["totals"]]],null]],[13],[1,"\\n      "],[10,1],[14,0,"ba-pill"],[12],[1,"br"],[13],[13],[1,"\\n    "],[10,1],[14,0,"ba-num muted"],[12],[1,[28,[32,2],[[30,0,["totals","raw"]]],null]],[1,"\\n      "],[10,1],[14,0,"ba-pill"],[12],[1,"raw"],[13],[13],[1,"\\n  "]],[]],[[[1,"\\n    "],[10,0],[14,0,"ba-sub-list"],[12],[1,"\\n"],[42,[28,[31,1],[[28,[31,1],[[30,0,["entrypoints"]]],null]],null],null,[[[1,"        "],[8,[32,3],null,[["@analysis","@baseline","@baselineClosure","@file","@filter","@loaded"],[[30,0,["graph"]],[28,[32,4],[[30,1],[30,0,["baselineFile"]]],null],[30,0,["baselineClosure"]],[30,1],[30,2],[30,3]]],null],[1,"\\n"]],[1]],null],[1,"    "],[13],[1,"\\n\\n"],[41,[30,0,["routeBundles"]],[[[1,"      "],[10,0],[14,0,"ba-hint"],[12],[1,"\\n        Loaded on demand, when a url matches.\\n      "],[13],[1,"\\n      "],[10,0],[14,0,"ba-sub-list"],[12],[1,"\\n"],[42,[28,[31,1],[[28,[31,1],[[30,0,["routeBundles"]]],null]],null],null,[[[1,"          "],[8,[32,3],null,[["@analysis","@baselineClosure","@file","@filter","@loaded","@urls"],[[30,0,["graph"]],[30,4,["base"]],[30,4,["file"]],[30,2],[30,3],[30,4,["urls"]]]],null],[1,"\\n"]],[4]],null],[1,"      "],[13],[1,"\\n"]],[]],null],[1,"  "]],[]]]]]],["f","@filter","@loaded","b"],["each","-track-array","if"]]`,moduleName:`(unknown template module)`,scope:()=>({Row:$,brotliLabel:X,fmt:Y,EntrypointCard:We,__keyword__eq:ae}),isStrictMode:!0}),this)}};function Ke(e,t,n){return!n||Z(t.plugin,n)||Object.keys(t.chunks).some(t=>e.chunkMatches(t,n))||Object.values(t.routeBundles).flat().some(e=>Z(e.url,n))}const qe={files:0,raw:0,brotli:0,brotliReady:!0};function Je(e,t){return{files:e.files+t.files,raw:e.raw+t.raw,brotli:e.brotli+t.brotli,brotliReady:e.brotliReady&&t.brotliReady}}var Ye=class extends E{static{S(this.prototype,`query`,[_],function(){return``})}#e=(x(this,`query`),void 0);static{S(this.prototype,`scope`,[_],function(){return`all`})}#t=(x(this,`scope`),void 0);get filter(){return this.query.trim().toLowerCase()}get core(){return this.scope===`plugins`?null:this.args.core}get plugins(){return this.scope===`core`?null:this.args.plugins}get shownTotals(){return[this.core?.loadedTotals,this.plugins?.loadedTotals].filter(Boolean).reduce(Je,qe)}get chunkCount(){return(this.core?.chunkCount??0)+(this.plugins?.chunkCount??0)}get baselineFile(){let{entrypoints:e,chunks:t}=this.args.core;return e.find(e=>t[e].name===`discourse`)??e[0]}get baselineClosure(){return this.args.core.staticClosure(this.baselineFile)}static{T(this.prototype,`baselineClosure`,[M])}get visibleEntrypoints(){if(!this.core)return[];let e=this.baselineFile,t=this.#n([...this.core.entrypoints,...this.core.dynamicEntrypoints].filter(t=>t!==e).filter(e=>this.#i(e)));return(this.#i(e)?[e]:[]).concat(t)}static{T(this.prototype,`visibleEntrypoints`,[M])}get visiblePlugins(){if(!this.plugins)return[];let e=this.plugins.plugins.filter(e=>this.#a(e)&&Ke(this.plugins.graphFor(e),e,this.filter)),t=new Map(e.map(e=>[e,this.plugins.totalsFor(e).raw]));return e.sort((e,n)=>t.get(n)-t.get(e))}static{T(this.prototype,`visiblePlugins`,[M])}get empty(){return!this.visibleEntrypoints.length&&!this.visiblePlugins.length}updateFilter(e){this.query=e.target.value}static{T(this.prototype,`updateFilter`,[h])}setScope(e){this.scope=e}static{T(this.prototype,`setScope`,[h])}#n(e){let t=new Map(e.map(e=>[e,this.#r(e)]));return e.sort((e,n)=>t.get(n)-t.get(e))}#r(e){let t=this.baselineClosure;return[...this.core.visibleClosure(e)].filter(e=>!t.has(e)).reduce((e,t)=>e+this.core.sortSize(t),0)}#i(e){let t=e===this.baselineFile?null:this.baselineClosure;return this.core.cardVisible(e,this.filter,t)}#a(e){return Object.keys(e.chunks).some(e=>this.plugins.includes(e))}static{b(g({id:null,block:`[[[10,0],[14,0,"bundle-analyzer"],[12],[1,"\\n  "],[10,0],[14,0,"ba-header"],[12],[1,"\\n    "],[10,1],[14,0,"ba-sub"],[12],[1,"\\n      "],[1,[30,0,["chunkCount"]]],[1,"\\n      chunks ·\\n      "],[10,1],[14,0,"ba-loaded-dot"],[12],[1,"●"],[13],[1,"\\n      "],[1,[30,0,["shownTotals","files"]]],[1,"\\n      loaded,\\n      "],[1,[28,[32,0],[[30,0,["shownTotals"]]],null]],[1,"\\n      br\\n    "],[13],[1,"\\n  "],[13],[1,"\\n\\n  "],[8,[32,1],null,[["@filter","@onFilter","@onScope","@placeholder","@scope","@view"],[[30,0,["query"]],[30,0,["updateFilter"]],[30,0,["setScope"]],"Filter chunks, modules or plugins…",[30,0,["scope"]],[30,1]]],null],[1,"\\n\\n  "],[10,0],[12],[1,"\\n"],[42,[28,[31,1],[[28,[31,1],[[30,0,["visibleEntrypoints"]]],null]],null],null,[[[1,"      "],[8,[32,2],null,[["@analysis","@baseline","@baselineClosure","@file","@filter","@loaded"],[[30,0,["core"]],[28,[32,3],[[30,2],[30,0,["baselineFile"]]],null],[30,0,["baselineClosure"]],[30,2],[30,0,["filter"]],[30,0,["core","loaded"]]]],null],[1,"\\n"]],[2]],null],[42,[28,[31,1],[[28,[31,1],[[30,0,["visiblePlugins"]]],null]],null],null,[[[1,"      "],[8,[32,4],null,[["@analysis","@filter","@loaded","@plugin"],[[30,0,["plugins"]],[30,0,["filter"]],[30,0,["plugins","loaded"]],[30,3]]],null],[1,"\\n"]],[3]],null],[41,[30,0,["empty"]],[[[1,"      "],[10,0],[14,0,"ba-empty"],[12],[1,"No matches."],[13],[1,"\\n"]],[]],null],[1,"  "],[13],[1,"\\n"],[13]],["@view","f","p"],["each","-track-array","if"]]`,moduleName:`(unknown template module)`,scope:()=>({brotliLabel:X,AnalyzerToolbar:He,EntrypointCard:We,__keyword__eq:ae,PluginCard:Ge}),isStrictMode:!0}),this)}},Xe=class extends E{static{S(this.prototype,`analysis`,[_])}#e=(x(this,`analysis`),void 0);static{S(this.prototype,`plugins`,[_])}#t=(x(this,`plugins`),void 0);static{S(this.prototype,`error`,[_])}#n=(x(this,`error`),void 0);static{S(this.prototype,`pluginError`,[_])}#r=(x(this,`pluginError`),void 0);static{S(this.prototype,`warningAccepted`,[_],function(){return!1})}#i=(x(this,`warningAccepted`),void 0);view=new Ve;load=async()=>{let e;try{e=await this.#c(f(`/bundle-analysis.json`))}catch(e){this.#o||(this.error=e.message);return}let t=this.#c(e.core).then(e=>this.analysis=this.#s(new Le(e)),e=>{this.#o||(this.error=e.message)}),n=Promise.all(e.plugins.map(e=>this.#c(e))).then(e=>this.plugins=this.#s(new ze({plugins:e})),e=>{this.#o||(this.pluginError=e.message)});await Promise.all([t,n])};#a=[];#o=!1;willDestroy(){super.willDestroy(...arguments),this.#o=!0,this.#a.forEach(e=>e.teardown())}get ready(){return!!(this.analysis||this.plugins)}get showWarning(){return!1}acceptWarning(){this.warningAccepted=!0}static{T(this.prototype,`acceptWarning`,[h])}#s(e){return this.#o?null:(e.view=this.view,e.loaded=new Re(e.chunks),this.#a.push(e.loaded),e)}async#c(e){let t=await fetch(e);if(!t.ok)throw Error(`HTTP ${t.status}`);return t.json()}static{b(g({id:null,block:`[[[8,[32,0],[[24,0,"bundle-analyzer-modal"]],[["@closeModal","@title"],[[30,1],"Bundle analysis"]],[["body"],[[[[1,"\\n"],[41,[30,0,["showWarning"]],[[[1,"      "],[10,0],[14,0,"ba-warning"],[12],[1,"\\n        "],[10,"h2"],[12],[1,"Development build"],[13],[1,"\\n        "],[10,2],[12],[1,"Chunk splitting and sizes are completely different to production,\\n          and brotli sizes aren't available. Restart the server with\\n          EMBER_ENV=production."],[13],[1,"\\n        "],[8,[32,1],[[24,0,"btn-primary"]],[["@action","@translatedLabel"],[[30,0,["acceptWarning"]],"Open analyzer anyway"]],null],[1,"\\n      "],[13],[1,"\\n"]],[]],[[[1,"      "],[11,0],[4,[32,2],[[30,0,["load"]]],null],[12],[1,"\\n"],[41,[30,0,["error"]],[[[1,"          "],[10,0],[14,0,"ba-empty"],[12],[1,"\\n            Failed to load bundle-analysis.json:\\n            "],[1,[30,0,["error"]]],[1,"\\n          "],[13],[1,"\\n"]],[]],null],[41,[30,0,["pluginError"]],[[[1,"          "],[10,0],[14,0,"ba-empty"],[12],[1,"\\n            Failed to load bundle-analysis.json:\\n            "],[1,[30,0,["pluginError"]]],[1,"\\n          "],[13],[1,"\\n"]],[]],null],[41,[30,0,["ready"]],[[[1,"          "],[8,[32,3],null,[["@core","@plugins","@view"],[[30,0,["analysis"]],[30,0,["plugins"]],[30,0,["view"]]]],null],[1,"\\n"]],[]],null],[1,"      "],[13],[1,"\\n"]],[]]],[1,"  "]],[]]]]]],["@closeModal"],["if"]]`,moduleName:`(unknown template module)`,scope:()=>({DModal:pe,DButton:ee,didInsert:de,Report:Ye}),isStrictMode:!0}),this)}},Ze=class extends E{static{S(this.prototype,`modal`,[N])}#e=(x(this,`modal`),void 0);show(){this.modal.show(Xe)}static{T(this.prototype,`show`,[h])}static{b(g({id:null,block:`[[[11,"button"],[24,0,"bundle-analyzer-button"],[24,"title","Bundle analyzer"],[24,4,"button"],[4,[32,0],["click",[30,0,["show"]]],null],[12],[1,"\\n  "],[1,[28,[32,1],["chart-column"],null]],[1,"\\n"],[13]],[],[]]`,moduleName:`(unknown template module)`,scope:()=>({on:v,dIcon:D}),isStrictMode:!0}),this)}},Qe=class extends E{togglePluginOutlets(){F.pluginOutletDebug=!F.pluginOutletDebug}static{T(this.prototype,`togglePluginOutlets`,[h])}static{b(g({id:null,block:`[[[11,"button"],[16,0,[28,[32,0],["toggle-plugin-outlets",[52,[32,1,["pluginOutletDebug"]],"--active"]],null]],[16,"title",[28,[32,2],["dev_tools.toggle_plugin_outlet_debug"],null]],[4,[32,3],["click",[30,0,["togglePluginOutlets"]]],null],[12],[1,"\\n  "],[1,[28,[32,4],["plug"],null]],[1,"\\n"],[13]],[],["if"]]`,moduleName:`(unknown template module)`,scope:()=>({dConcatClass:O,devToolsState:F,i18n:C,on:v,dIcon:D}),isStrictMode:!0}),this)}},$e=class extends E{get safeModeActive(){return new URLSearchParams(window.location.search).has(`safe_mode`)}toggleSafeMode(){let e=new URLSearchParams(window.location.search);e.has(`safe_mode`)?e.delete(`safe_mode`):e.set(`safe_mode`,`no_themes,no_plugins`),window.location.search=e.toString()}static{T(this.prototype,`toggleSafeMode`,[h])}static{b(g({id:null,block:`[[[11,"button"],[16,0,[28,[32,0],["toggle-safe-mode",[52,[30,0,["safeModeActive"]],"--active"]],null]],[16,"title",[28,[32,1],["dev_tools.toggle_safe_mode"],null]],[4,[32,2],["click",[30,0,["toggleSafeMode"]]],null],[12],[1,"\\n  "],[1,[28,[32,3],["truck-medical"],null]],[1,"\\n"],[13]],[],["if"]]`,moduleName:`(unknown template module)`,scope:()=>({dConcatClass:O,i18n:C,on:v,dIcon:D}),isStrictMode:!0}),this)}},et=class extends E{static{S(this.prototype,`site`,[N])}#e=(x(this,`site`),void 0);static{b(g({id:null,block:`[[[41,[30,0,["site","can_see_styleguide"]],[[[1,"  "],[10,3],[15,"aria-label",[28,[32,0],["dev_tools.open_styleguide"],null]],[14,0,"dev-tools-toolbar__link open-styleguide"],[14,"data-auto-route","true"],[15,6,[28,[32,1],["/styleguide"],null]],[15,"title",[28,[32,0],["dev_tools.open_styleguide"],null]],[12],[1,"\\n    "],[1,[28,[32,2],["paintbrush"],null]],[1,"\\n  "],[13],[1,"\\n"]],[]],null]],[],["if"]]`,moduleName:`(unknown template module)`,scope:()=>({i18n:C,getURL:f,dIcon:D}),isStrictMode:!0}),this)}},tt=class extends E{static{S(this.prototype,`siteSettings`,[N])}#e=(x(this,`siteSettings`),void 0);get upcomingChanges(){return this.siteSettings.currentUserUpcomingChanges}toggleUpcomingChangesDebug(e){this.siteSettings[e]=!this.siteSettings[e],this.siteSettings.currentUserUpcomingChanges[e]=!this.siteSettings.currentUserUpcomingChanges[e]}static{T(this.prototype,`toggleUpcomingChangesDebug`,[h])}isChecked(e){return this.upcomingChanges[e]}static{T(this.prototype,`isChecked`,[m])}static{b(g({id:null,block:`[[[8,[32,0],null,[["@identifier","@modalForMobile","@title","@triggerClass","@triggerComponent"],["upcoming-changes-debug-menu",false,[28,[32,1],["dev_tools.toggle_upcoming_changes_debug"],null],[28,[32,2],["toggle-upcoming-changes-menu",[52,[30,0,["isActive"]],"--active"]],null],[28,[32,3],["button"],null]]],[["trigger","content"],[[[[1,"\\n    "],[1,[28,[32,4],["flask"],null]],[1,"\\n  "]],[]],[[[1,"\\n    "],[10,0],[14,0,"upcoming-changes-debug-menu"],[12],[1,"\\n"],[42,[28,[31,2],[[30,0,["upcomingChanges"]]],null],null,[[[1,"        "],[10,"label"],[12],[1,"\\n          "],[11,"input"],[16,"checked",[28,[30,0,["isChecked"]],[[30,2]],null]],[24,4,"checkbox"],[4,[32,5],["change",[28,[32,6],[[30,0,["toggleUpcomingChangesDebug"]],[30,2]],null]],null],[12],[13],[1,"\\n          "],[1,[30,2]],[1,"\\n        "],[13],[1,"\\n"]],[1,2]],null],[1,"    "],[13],[1,"\\n  "]],[]]]]]],["( unused value )","changeSettingName"],["if","each","-each-in"]]`,moduleName:`(unknown template module)`,scope:()=>({DMenu:ce,i18n:C,dConcatClass:O,dElement:ne,dIcon:D,on:v,fn:ie}),isStrictMode:!0}),this)}},nt=class extends E{toggleVerboseLocalization(){w.verbose?w.disableVerboseLocalizationSession():w.enableVerboseLocalizationSession(),window.location.reload()}static{T(this.prototype,`toggleVerboseLocalization`,[h])}static{b(g({id:null,block:`[[[11,"button"],[16,0,[28,[32,0],["toggle-verbose-localization",[52,[32,1,["verbose"]],"--active"]],null]],[16,"title",[28,[32,2],["dev_tools.toggle_verbose_localization"],null]],[4,[32,3],["click",[30,0,["toggleVerboseLocalization"]]],null],[12],[1,"\\n  "],[1,[28,[32,4],["scroll"],null]],[1,"\\n"],[13]],[],["if"]]`,moduleName:`(unknown template module)`,scope:()=>({dConcatClass:O,I18n:w,i18n:C,on:v,dIcon:D}),isStrictMode:!0}),this)}};const rt=[{id:`plugin-outlet-debug`,component:Qe},{id:`block-debug`,component:Ae},{id:`upcoming-changes-debug`,component:tt},{id:`safe-mode`,component:$e},{id:`verbose-localization`,component:nt},{id:`styleguide`,component:et},{id:`bundle-analyzer`,component:Ze}];var it=class extends E{static{S(this.prototype,`activeDragOffset`,[_],function(){return null})}#e=(x(this,`activeDragOffset`),void 0);static{S(this.prototype,`ownSize`,[_],function(){return 0})}#t=(x(this,`ownSize`),void 0);static{S(this.prototype,`top`,[_],function(){return 250})}#n=(x(this,`top`),void 0);get dragging(){return this.activeDragOffset!==null}get style(){let e=Math.max(this.top,0);return y(`top: min(100dvh - ${this.ownSize}px, ${e}px);`)}disableDevTools(){w.disableVerboseLocalizationSession(),window.disableDevTools()}static{T(this.prototype,`disableDevTools`,[h])}didStartDrag(e){let t=e.target.closest(`.dev-tools-toolbar`);this.activeDragOffset=e.pageY-t.getBoundingClientRect().top}static{T(this.prototype,`didStartDrag`,[h])}didEndDrag(){this.activeDragOffset=null}static{T(this.prototype,`didEndDrag`,[h])}dragMove(e){this.top=e.pageY-this.activeDragOffset}static{T(this.prototype,`dragMove`,[h])}onResize(e){this.ownSize=e[0].contentRect.height}static{T(this.prototype,`onResize`,[h])}static{b(g({id:null,block:`[[[11,0],[16,0,[28,[32,0],["dev-tools-toolbar",[52,[30,0,["dragging"]],"--dragging"]],null]],[16,5,[30,0,["style"]]],[4,[32,1],[[30,0,["onResize"]]],null],[12],[1,"\\n  "],[11,"button"],[24,0,"gripper"],[16,"title",[28,[32,2],["dev_tools.drag_to_move"],null]],[24,4,"button"],[4,[32,3],null,[["onDragStart","onDrag","onDragEnd","cancelCommits","bodyClass"],[[30,0,["didStartDrag"]],[30,0,["dragMove"]],[30,0,["didEndDrag"]],true,"dragging"]]],[12],[1,"\\n    "],[1,[28,[32,4],["grip-vertical"],null]],[1,"\\n  "],[13],[1,"\\n"],[42,[28,[31,2],[[28,[31,2],[[32,5]],null]],null],"id",[[[1,"    "],[8,[30,1,["component"]],null,null,null],[1,"\\n"]],[1]],null],[1,"  "],[11,"button"],[24,0,"disable-dev-tools"],[16,"title",[28,[32,2],["dev_tools.disable_dev_tools"],null]],[24,4,"button"],[4,[32,6],["click",[30,0,["disableDevTools"]]],null],[12],[1,"\\n    "],[1,[28,[32,4],["xmark"],null]],[1,"\\n  "],[13],[1,"\\n"],[13]],["tool"],["if","each","-track-array"]]`,moduleName:`(unknown template module)`,scope:()=>({dConcatClass:O,dOnResize:fe,i18n:C,dPointerDrag:ue,dIcon:D,CORE_TOOLS:rt,on:v}),isStrictMode:!0}),this)}};function at(){Ce(),ke(),Se(),r(e=>{e.renderInOutlet(`above-site-header`,it)})}export{at as init};
//# sourceMappingURL=../map/dev-tools-k0i69p0q.digested.js.map