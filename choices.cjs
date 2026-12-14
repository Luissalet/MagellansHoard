// The option revision binds positions to one control, including its initial selection.
const { createHash } = require("node:crypto");

function inspectOptions(n, request) {
  if (n.localName !== "select" || !n.isConnected || n.matches(":disabled") ||
      n.closest('[inert],[aria-disabled="true"],[aria-readonly="true"]') ||
      !n.checkVisibility({opacityProperty:true,visibilityProperty:true}))
    throw Error("Choose an enabled, visible native select");
  if (n.options.length > 10000) throw Error("Option list exceeds 10000 entries");
  // A collapsed native dropdown does not give each option a layout box.
  // Inspect its styles and group rather than relying on option geometry.
  const hidden = element => {
    if (!element) return false;
    const style = getComputedStyle(element);
    return style.display === "none" || style.visibility !== "visible" || style.opacity === "0";
  };
  const rows = Array.from(n.options, (o, index) => ({
    index, name:o.label, value:o.value, group:o.closest("optgroup")?.label,
    disabled:o.matches(":disabled") || !!o.closest('[hidden],[aria-disabled="true"],[inert]') ||
      hidden(o) || hidden(o.closest("optgroup")),
    selected:o.selected
  }));
  const encoded = JSON.stringify({multiple:n.multiple,rows});
  if (encoded.length > 1000000) throw Error("Option text is too large");
  if (!request) return encoded;
  if (encoded !== request.expected) throw Error("Options changed. Inspect the list again.");
  const wanted = new Set(request.indices);
  if (rows.some(o => o.selected !== wanted.has(o.index))) {
    for (const o of n.options) o.selected = wanted.has(o.index);
    n.dispatchEvent(new Event("input",{bubbles:true,composed:true}));
    n.dispatchEvent(new Event("change",{bubbles:true}));
  }
}

async function optionAction(r, handle) {
  const encoded = await handle.evaluate(inspectOptions);
  const revision = createHash("sha256").update(r.ref+"\n"+encoded).digest("hex");
  const {multiple,rows} = JSON.parse(encoded);
  const offset = r.offset ?? 0;
  if ((r.op === "choose" || offset || r.revision) && revision !== r.revision)
    throw Error("Options changed. Inspect the list again.");
  if (r.op === "options") {
    if (!Number.isInteger(offset) || offset < 0 || (offset && offset >= rows.length))
      throw Error("Option offset out of range");
    return {options_page:{
      ref:r.ref, revision, multiple, offset, total:rows.length,
      next:offset+32 < rows.length ? offset+32 : undefined,
      selected:rows.filter(o=>o.selected).map(o=>o.index),
      rows:rows.slice(offset,offset+32).map(o=>({...o,name:o.name.slice(0,320),
        value:o.value.slice(0,320),group:o.group?.slice(0,160),
        truncated:o.name.length>320||o.value.length>320||o.group?.length>160||undefined}))
    }};
  }
  const clear = r.value==="clear" && multiple && !r.indices;
  const ids = clear ? [] : r.indices;
  if (!Array.isArray(ids) || (!clear && (!ids.length || r.value)) || ids.length>64 ||
      (!multiple && ids.length!==1) || new Set(ids).size!==ids.length ||
      ids.some(i=>!Number.isInteger(i)||!rows[i]||rows[i].disabled) ||
      multiple && rows.some(o=>o.disabled&&o.selected))
    throw Error("Provide enabled option indices or explicitly clear a multiple select");
  await handle.evaluate(inspectOptions,{expected:encoded,indices:ids});
  const expected = JSON.stringify({multiple,rows:rows.map(o=>({...o,selected:ids.includes(o.index)}))});
  await new Promise(resolve=>setTimeout(resolve,200));
  const actual = await handle.evaluate(inspectOptions).catch(()=>null);
  return {indices:ids, verified:actual===expected};
}

module.exports={optionAction};
