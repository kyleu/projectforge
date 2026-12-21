export function els<T extends HTMLElement = HTMLElement>(
  selector: string,
  context: ParentNode = document
): readonly T[] {
  return Array.from(context.querySelectorAll<T>(selector));
}

export function opt<T extends HTMLElement = HTMLElement>(
  selector: string,
  context: ParentNode = document
): T | undefined {
  return context.querySelector<T>(selector) ?? undefined;
}

export function byId(id: string): HTMLElement | undefined {
  return document.getElementById(id) ?? undefined;
}

export function req<T extends HTMLElement>(selector: string, context?: Element): T {
  const res = opt<T>(selector, context);
  if (!res) {
    throw new Error(`no element found for selector [${selector}]`);
  }
  return res;
}

export function setHTML(el: string | HTMLElement, html: string) {
  if (typeof el === "string") {
    el = req(el);
  }
  el.innerHTML = html;
  return el;
}

export function setDisplay(el: string | HTMLElement, condition: boolean, v = "block") {
  if (typeof el === "string") {
    el = req(el);
  }

  el.style.display = condition ? v : "none";
  return el;
}

export function clear(el: string | HTMLElement) {
  return setHTML(el, "");
}

export function setText(el: string | HTMLElement, text: string): HTMLElement {
  if (typeof el === "string") {
    el = req(el);
  }
  el.innerText = text;
  return el;
}
