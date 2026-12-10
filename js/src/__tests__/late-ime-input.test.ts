import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Terminal } from "@xterm/xterm";
import { installLateImeInput } from "../late-ime-input";

// Stands in for xterm's real input paths. `stuck` models a third-party iOS
// keyboard that leaves CompositionHelper in a composing state: keyCode 229
// then returns without scheduling the textarea diff, and composed inserts
// are rejected while a keydown is open.
function makeTerm(stuck = false) {
  const textarea = document.createElement("textarea");
  document.body.appendChild(textarea);
  const dataCbs: Array<(data: string) => void> = [];
  const delivered: string[] = [];
  let keyDownSeen = false;
  let composing = false;

  const fireData = (data: string) => {
    delivered.push(data);
    dataCbs.forEach((cb) => cb(data));
  };
  const term = {
    textarea,
    onData(cb: (data: string) => void) {
      dataCbs.push(cb);
      return { dispose: () => dataCbs.splice(dataCbs.indexOf(cb), 1) };
    },
    input(data: string) { fireData(data); },
  } as unknown as Terminal;

  textarea.addEventListener("keydown", (ev: KeyboardEvent) => {
    keyDownSeen = true;
    if (ev.keyCode !== 229 || stuck || composing) return;
    const oldValue = textarea.value;
    setTimeout(() => {
      const diff = textarea.value.replace(oldValue, "");
      if (diff) fireData(diff);
    }, 0);
  });
  textarea.addEventListener("keypress", (ev: KeyboardEvent) => {
    if (ev.key.length === 1) fireData(ev.key);
  });
  textarea.addEventListener("input", (ev: Event) => {
    const input = ev as InputEvent;
    if (input.inputType === "insertText" && input.data && (!input.composed || !keyDownSeen)) {
      fireData(input.data);
    }
  });
  textarea.addEventListener("keyup", () => { keyDownSeen = false; });
  textarea.addEventListener("compositionstart", () => { composing = true; });
  textarea.addEventListener("compositionend", () => {
    composing = false;
    setTimeout(() => fireData(textarea.value), 0);
  });

  return { term, textarea, delivered };
}

function key(textarea: HTMLTextAreaElement, type: string, init: KeyboardEventInit = {}) {
  textarea.dispatchEvent(new KeyboardEvent(type, { bubbles: true, ...init }));
}

function insert(textarea: HTMLTextAreaElement, data: string, composed = true) {
  textarea.value += data;
  textarea.dispatchEvent(new InputEvent("input", {
    inputType: "insertText", data, composed, bubbles: true,
  }));
}

const settle = () => new Promise((r) => setTimeout(r, 30));

beforeEach(() => { document.body.innerHTML = ""; });
afterEach(() => { vi.useRealTimers(); });

describe("late soft-keyboard insert recovery", () => {
  it("recovers English letters when xterm sends nothing for a 229 keydown", async () => {
    const { term, textarea, delivered } = makeTerm(true);
    installLateImeInput(term);
    for (const ch of "asdf") {
      key(textarea, "keydown", { key: ch, keyCode: 229, which: 229 });
      insert(textarea, ch);
      key(textarea, "keyup", { key: ch, keyCode: ch.charCodeAt(0) - 32 });
    }
    await settle();
    expect(delivered).toEqual(["a", "s", "d", "f"]);
  });

  it("does not duplicate a 229 insert xterm already sent", async () => {
    const { term, textarea, delivered } = makeTerm();
    installLateImeInput(term);
    key(textarea, "keydown", { key: "a", keyCode: 229, which: 229 });
    insert(textarea, "a");
    await settle();
    expect(delivered).toEqual(["a"]);
  });

  it("does not duplicate ordinary desktop typing", async () => {
    const { term, textarea, delivered } = makeTerm();
    installLateImeInput(term);
    key(textarea, "keydown", { key: "a", keyCode: 65 });
    key(textarea, "keypress", { key: "a" });
    insert(textarea, "a", false);
    key(textarea, "keyup", { key: "a", keyCode: 65 });
    await settle();
    expect(delivered).toEqual(["a", "a"]); // xterm's keypress + non-composed input
  });

  it("does not duplicate a committed composition", async () => {
    const { term, textarea, delivered } = makeTerm();
    installLateImeInput(term);
    textarea.dispatchEvent(new CompositionEvent("compositionstart", { bubbles: true }));
    key(textarea, "keydown", { key: "你好", keyCode: 229, which: 229 });
    insert(textarea, "你好");
    textarea.dispatchEvent(new CompositionEvent("compositionend", { bubbles: true }));
    await settle();
    expect(delivered).toEqual(["你好"]);
  });

  it("stops recovering after dispose", async () => {
    const { term, textarea, delivered } = makeTerm(true);
    installLateImeInput(term).dispose();
    key(textarea, "keydown", { key: "a", keyCode: 229, which: 229 });
    insert(textarea, "a");
    await settle();
    expect(delivered).toEqual([]);
  });
});
