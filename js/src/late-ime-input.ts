// iOS third-party keyboards (e.g. WeChat Input Method) deliver English
// characters as keydown(keyCode=229) -> input(insertText, composed=true) ->
// keyup(real keyCode), with no keypress and no composition events. xterm.js 6
// drops those: CompositionHelper.keydown returns early once its composition
// state is stuck, so its deferred textarea diff never runs, and _inputEvent
// rejects the insert while _keyDownSeen is set. Chinese input still works
// through xterm's composition path and must be left alone.
//
// For exactly that shape, intercept the insert in the capture phase before
// xterm sees it, forward it through term.input() (keeping the mobile modifier
// transformer and chunking), and restore the textarea value captured at
// keydown. The restore makes xterm's deferred diff empty instead of a
// duplicate send.

import { IDisposable, Terminal } from "@xterm/xterm";

export function installLateImeInput(term: Terminal): IDisposable {
    const textarea = term.textarea;
    if (!textarea) {
        return { dispose() { /* nothing to clean up */ } };
    }

    let armed = false;
    let composing = false;
    let baseline = "";

    // Capture phase runs before xterm's textarea listeners.
    const onKeyDown = (ev: KeyboardEvent) => {
        composing = ev.isComposing;
        armed = !composing && ev.keyCode === 229;
        if (armed) {
            baseline = textarea.value;
        }
    };

    const onInput = (ev: Event) => {
        if (!armed || composing) {
            return;
        }
        const input = ev as InputEvent;
        if (input.inputType !== "insertText" || !input.composed || !input.data) {
            return;
        }
        armed = false;
        ev.stopImmediatePropagation();
        term.input(input.data, true);
        // xterm's deferred diff compares against the value captured at
        // keydown; restoring it prevents a duplicate send.
        textarea.value = baseline;
    };

    const onCompositionStart = () => {
        composing = true;
        armed = false;
    };

    const onCompositionEnd = () => {
        composing = false;
        armed = false;
    };

    document.addEventListener("keydown", onKeyDown, true);
    document.addEventListener("input", onInput, true);
    textarea.addEventListener("compositionstart", onCompositionStart, true);
    textarea.addEventListener("compositionend", onCompositionEnd, true);

    return {
        dispose() {
            document.removeEventListener("keydown", onKeyDown, true);
            document.removeEventListener("input", onInput, true);
            textarea.removeEventListener("compositionstart", onCompositionStart, true);
            textarea.removeEventListener("compositionend", onCompositionEnd, true);
        },
    };
}
