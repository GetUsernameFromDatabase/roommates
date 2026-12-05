// the page's one emoji picker (emoji-picker-element), see the emojiPanel component; two kinds of button open it
//
//   [data-emoji-insert="<selector>"]  puts the picked emoji into the field the selector finds,
//     a textarea or input directly; any other element gets a bubbling "emoji-insert" CustomEvent
//     with detail.emoji and handles it itself (the note editor)
//   [data-emoji-react="<url>"]  POSTs {emoji} to the url with htmx, the response replaces the element
//     named by the button's data-emoji-target (a selector), taking data-emoji-select from the response
//
// the picker and its ~430 KB of data load on the first open, not with every page that has the panel
var emojiPicker = null;
var emojiLoading = null;
// the open button and what to do with a pick
var emojiOpen = null;

function emojiPanel() {
  return document.getElementById("emoji-panel");
}

function emojiLoad() {
  var panel = emojiPanel();
  emojiLoading =
    emojiLoading ||
    import("./lib/emoji-picker/picker.js").then(function (m) {
      var picker = new m.default({
        locale: panel.dataset.locale,
        dataSource: panel.dataset.dataSource,
        i18n: JSON.parse(panel.dataset.i18n),
      });
      picker.addEventListener("emoji-click", function (e) {
        if (emojiOpen) emojiOpen.pick(e.detail.unicode);
      });
      panel.append(picker);
      emojiPicker = picker;
      return picker;
    });
  // a failed load is tried again on the next open
  emojiLoading.catch(function () {
    emojiLoading = null;
  });
  return emojiLoading;
}

// on a touch screen the phone's back button closes the panel rather than leaving the page:
// opening adds a history entry, closing any other way takes it back
var emojiHistory = false;
// the popstate of that taking back is still to come
var emojiUnwinding = false;

function emojiClose(refocus, byBack) {
  if (!emojiOpen) return;
  var btn = emojiOpen.btn;
  var picked = emojiOpen.picked;
  emojiOpen = null;
  emojiPanel().hidden = true;
  document.documentElement.removeAttribute("data-emoji-sheet");
  if (emojiHistory) {
    emojiHistory = false;
    if (!byBack) {
      emojiUnwinding = true;
      history.back();
    }
  }
  // htmx clones the page for its history, a cloned picker starts with the package's CDN data source
  if (emojiPicker) emojiPicker.remove();
  btn.setAttribute("aria-expanded", "false");
  // after a pick the typing goes on where the emoji went; on touch screens focusing would bring the keyboard up
  if (picked && matchMedia("(pointer: fine)").matches) picked.focus();
  else if (refocus) btn.focus();
}

// on phones the stylesheet makes it a bottom sheet, and data-emoji-sheet fits the page above it
function emojiPlace(panel, btn) {
  if (matchMedia("(max-width: 639px)").matches) {
    panel.style.top = "";
    panel.style.left = "";
    document.documentElement.style.setProperty("--emoji-sheet", panel.offsetHeight + "px");
    document.documentElement.setAttribute("data-emoji-sheet", "");
    return;
  }
  var rect = btn.getBoundingClientRect();
  var top = rect.top - panel.offsetHeight - 8;
  if (top < 4) top = rect.bottom + 8;
  panel.style.top = Math.max(4, Math.min(top, innerHeight - panel.offsetHeight - 4)) + "px";
  panel.style.left = Math.max(4, Math.min(rect.left, innerWidth - panel.offsetWidth - 4)) + "px";
}

// the panel stays open for the next pick, so focus stays in the picker
function emojiInsert(target, emoji) {
  if (!target.matches("textarea, input")) {
    // the note editor has to focus itself to insert
    var inPicker = emojiPicker.shadowRoot.activeElement;
    target.dispatchEvent(new CustomEvent("emoji-insert", { bubbles: true, detail: { emoji: emoji } }));
    if (inPicker) inPicker.focus();
    emojiAboveSheet();
    return;
  }
  target.setRangeText(emoji, target.selectionStart, target.selectionEnd, "end");
  // the chat's Send state listens to input
  target.dispatchEvent(new Event("input", { bubbles: true }));
}

// the note scrolls with the page: scroll the emoji just put in up above the sheet
function emojiAboveSheet() {
  var sel = getSelection();
  if (!document.documentElement.hasAttribute("data-emoji-sheet") || !sel.rangeCount) return;
  var rect = sel.getRangeAt(0).getBoundingClientRect();
  // a caret on an empty line has no box, its line has
  if (!rect.height) {
    var node = sel.focusNode;
    rect = (node.nodeType === Node.ELEMENT_NODE ? node : node.parentElement).getBoundingClientRect();
  }
  var over = rect.bottom + 8 - emojiPanel().getBoundingClientRect().top;
  if (over > 0) scrollBy(0, over);
}

document.addEventListener("click", async function (e) {
  var btn = e.target.closest("[data-emoji-insert], [data-emoji-react]");
  if (!btn || !emojiPanel()) return;
  if (emojiOpen && emojiOpen.btn === btn) {
    emojiClose(false);
    return;
  }
  emojiClose(false);
  var mine = {
    btn: btn,
    pick: function (emoji) {
      // a reaction is a post that refreshes the messages; the swap replaces btn, its data still names the message
      if (btn.dataset.emojiReact) {
        htmx.ajax("POST", btn.dataset.emojiReact, {
          values: { emoji: emoji },
          target: btn.dataset.emojiTarget,
          select: btn.dataset.emojiSelect,
          swap: "outerHTML",
        });
        return;
      }
      var target = document.querySelector(btn.dataset.emojiInsert);
      if (!target) return;
      mine.picked = target;
      emojiInsert(target, emoji);
    },
  };
  emojiOpen = mine;
  btn.setAttribute("aria-expanded", "true");
  try {
    await emojiLoad();
  } catch (err) {
    console.warn("emoji picker could not be loaded", err);
    if (emojiOpen === mine) emojiClose(false);
    return;
  }
  // closed or another button opened while it loaded
  if (emojiOpen !== mine) return;
  // the page was swapped meanwhile (back from history), nothing to open on
  if (!document.contains(btn)) {
    emojiClose(false);
    return;
  }
  var panel = emojiPanel();
  panel.append(emojiPicker);
  panel.hidden = false;
  emojiPlace(panel, btn);
  mine.width = innerWidth;
  // a quick reopen while the last entry is still being taken back goes without one
  if (matchMedia("(pointer: coarse)").matches && !emojiUnwinding && !emojiHistory) {
    history.pushState(null, "");
    emojiHistory = true;
  }
  // on touch screens the search would bring the keyboard up over the emoji
  if (matchMedia("(pointer: fine)").matches) {
    var search = emojiPicker.shadowRoot && emojiPicker.shadowRoot.getElementById("search");
    if (search) search.focus();
  }
});

// capturing, so it runs before htmx's handler, which would restore the page from its cache
window.addEventListener(
  "popstate",
  function (e) {
    if (emojiUnwinding) {
      emojiUnwinding = false;
      e.stopImmediatePropagation();
      // a panel opened during the unwinding has no entry yet
      if (emojiOpen && !emojiHistory && matchMedia("(pointer: coarse)").matches) {
        history.pushState(null, "");
        emojiHistory = true;
      }
    } else if (emojiHistory) {
      e.stopImmediatePropagation();
      emojiClose(false, true);
    }
  },
  true,
);

document.addEventListener("keydown", function (e) {
  if (e.key === "Escape" && emojiOpen) emojiClose(true);
});

document.addEventListener("pointerdown", function (e) {
  if (emojiOpen && !emojiPanel().contains(e.target) && !emojiOpen.btn.contains(e.target)) emojiClose(false);
});

// the panel is placed from the button's position at open, a phone's address bar only changes the height
window.addEventListener("resize", function () {
  if (emojiOpen && emojiOpen.width !== innerWidth) emojiClose(false);
});
