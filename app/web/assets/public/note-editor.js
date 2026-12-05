// the note editor: the formatted note is edited in place and turndown writes it back as markdown
// into the form's textarea on every change, so a note nobody touched keeps its markdown as typed;
// the words on top set what is typed next or the line the cursor is on, a bubble at a selection
// changes the selected text, the Markdown switch edits the textarea itself and switching back
// asks the server to format it
// htmx runs this file again when a swap renders its component again
if (!window.noteEditorLoaded) {
  window.noteEditorLoaded = true;

  var turndown = new TurndownService({
    headingStyle: "atx",
    bulletListMarker: "-",
    emDelimiter: "_",
    codeBlockStyle: "fenced",
    // the server renders with hard wraps, a plain newline is a line break
    br: "",
  });
  turndown.use(turndownPluginGfm.gfm);
  // a picked image is not uploaded yet, its place in the text is a placeholder the server fills on save
  turndown.addRule("attachedImage", {
    filter: function (node) {
      return node.nodeName === "IMG" && node.hasAttribute("data-attachment");
    },
    replacement: function (content, node) {
      return "![" + (node.getAttribute("alt") || "").replace(/[[\]]/g, "") + "](attachment:" + node.getAttribute("data-attachment") + ")";
    },
  });

  // the last selection in the editor, a tap on a tool or the link field takes focus from it
  var noteSelection = null;

  var escapeHTML = function (s) {
    return s.replace(/[&<>"]/g, function (c) {
      return { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c];
    });
  };

  // the link around the selection, if there is one
  var selectedLink = function (editor) {
    var node = noteSelection && noteSelection.commonAncestorContainer;
    var a = node && (node.nodeType === 1 ? node : node.parentElement).closest("a");
    return a && editor.contains(a) ? a : null;
  };

  var isOn = function (editor, b) {
    var cmd = b.dataset.cmd;
    if (cmd === "link") return !!selectedLink(editor);
    if (cmd === "formatBlock") return document.queryCommandValue("formatBlock").toLowerCase() === b.dataset.value;
    return document.queryCommandState(cmd);
  };

  // the bubble or the link panel above the selection, below it on touch where the phone's own
  // menu sits above, kept inside the paper
  var placeBubble = function (bubble, rect) {
    var paper = bubble.offsetParent;
    var box = paper.getBoundingClientRect();
    var below = window.matchMedia("(pointer: coarse)").matches;
    var left = rect.left + rect.width / 2 - box.left - bubble.offsetWidth / 2;
    var top = rect.top - box.top - bubble.offsetHeight - 8;
    // on the first line it would leave the paper, where a folded corner clips it
    if (below || top < 0) top = rect.bottom - box.top + 8;
    bubble.style.left = Math.max(4, Math.min(left, paper.clientWidth - bubble.offsetWidth - 4)) + "px";
    bubble.style.top = top + "px";
  };

  // lights the tools whose style is on where the cursor is
  var refreshPressed = function (editor) {
    document.querySelectorAll("#note-tools [aria-pressed], #note-bubble [aria-pressed]").forEach(function (b) {
      b.setAttribute("aria-pressed", String(isOn(editor, b)));
    });
  };

  document.addEventListener("selectionchange", function () {
    var editor = document.getElementById("note-editor");
    var bubble = document.getElementById("note-bubble");
    var linkRow = document.getElementById("note-link");
    var s = document.getSelection();
    if (!editor || editor.hidden) return;
    if (!s.rangeCount || !editor.contains(s.anchorNode)) {
      // the selection left the note, the bubble goes too unless it is being used
      if (!bubble.contains(document.activeElement) && !linkRow.contains(document.activeElement)) {
        bubble.hidden = true;
      }
      return;
    }
    noteSelection = s.getRangeAt(0);
    refreshPressed(editor);
    if (!linkRow.hidden) return;
    bubble.hidden = s.isCollapsed;
    if (!s.isCollapsed) placeBubble(bubble, noteSelection.getBoundingClientRect());
  });

  htmx.onLoad(function () {
    var editor = document.getElementById("note-editor");
    if (!editor || editor.dataset.ready) return;
    editor.dataset.ready = "1";
    var raw = document.getElementById("note-body");
    var hint = document.getElementById("note-body-hint");
    var tools = document.getElementById("note-tools");
    var bubble = document.getElementById("note-bubble");
    var linkRow = document.getElementById("note-link");
    var linkURL = document.getElementById("note-link-url");
    var linkText = document.getElementById("note-link-text");
    var linkError = document.getElementById("note-link-error");
    var linkAdd = linkRow.querySelector("[data-link-add]");
    var linkRemove = linkRow.querySelector("[data-link-remove]");
    // the link being changed, null while adding one
    var editing = null;
    var failed = document.getElementById("note-render-failed");
    var imagesError = document.getElementById("note-images-error");
    var markdown = tools.querySelector('[data-slot="switch"]');
    var commands = document.querySelectorAll("#note-tools [data-cmd], #note-bubble [data-cmd]");
    var emojiButton = tools.querySelector("[data-emoji-insert]");
    var picker = document.getElementById("note-image-input");
    // the images picked or pasted since the page opened, a placeholder's number is the index here
    var images = [];
    noteSelection = null;

    // the tooltips say Ctrl, a Mac has Command
    var isMac = /Mac|iPhone|iPad/.test(navigator.platform);
    if (isMac) {
      document.querySelectorAll("kbd[data-shortcut]").forEach(function (k) {
        k.textContent = "⌘" + k.dataset.shortcut;
      });
    }

    // Enter starts a paragraph, Shift+Enter a line break
    document.execCommand("defaultParagraphSeparator", false, "p");

    // the switch is driven from here, it only flips once the formatted view is back
    var setMarkdown = function (on) {
      markdown.setAttribute("aria-checked", String(on));
      [markdown, markdown.firstElementChild].forEach(function (el) {
        el.toggleAttribute("data-checked", on);
        el.toggleAttribute("data-unchecked", !on);
      });
      markdown.nextElementSibling.checked = on;
    };

    var show = function (formatted) {
      editor.hidden = !formatted;
      raw.hidden = formatted;
      hint.hidden = formatted;
      closeBubble();
      tools.querySelectorAll("[data-cmd]").forEach(function (b) {
        b.disabled = !formatted;
      });
      setMarkdown(!formatted);
      emojiButton.dataset.emojiInsert = formatted ? "#note-editor" : "#note-body";
    };

    var restore = function () {
      editor.focus();
      if (!noteSelection) return;
      var s = document.getSelection();
      s.removeAllRanges();
      s.addRange(noteSelection);
    };

    var clearLinkError = function () {
      linkError.hidden = true;
      linkURL.removeAttribute("aria-invalid");
    };

    var closeBubble = function () {
      clearLinkError();
      linkURL.value = "";
      linkText.value = "";
      linkRow.hidden = true;
      bubble.hidden = true;
    };

    // selects all of the link being changed, so it is replaced or unlinked whole
    var selectEditing = function () {
      restore();
      var range = document.createRange();
      range.selectNode(editing);
      document.getSelection().removeAllRanges();
      document.getSelection().addRange(range);
    };

    // the text and address fields in the bubble, at the selection or the cursor, filled from
    // the link the cursor is in or the selected text
    var openLink = function () {
      var rect = noteSelection ? noteSelection.getBoundingClientRect() : editor.getBoundingClientRect();
      // a cursor in an empty line has no box, the line's element has one
      if (!rect.height && noteSelection) {
        var node = noteSelection.startContainer;
        rect = (node.nodeType === 1 ? node : node.parentElement).getBoundingClientRect();
      }
      editing = selectedLink(editor);
      linkText.value = editing ? editing.textContent : noteSelection ? noteSelection.toString() : "";
      linkURL.value = editing ? editing.getAttribute("href") : "";
      linkAdd.textContent = editing ? linkAdd.dataset.edit : linkAdd.dataset.new;
      linkRemove.hidden = !editing;
      bubble.hidden = true;
      linkRow.hidden = false;
      placeBubble(linkRow, rect);
      (linkText.value ? linkURL : linkText).focus();
    };

    var addLink = function () {
      var url = linkURL.value.trim();
      // "example.com" means the web page, not a path on this site
      // "localhost:8090" has no scheme either, only "scheme://", mailto: and tel: do
      if (url && !/^([a-z][a-z0-9+.-]*:\/\/|mailto:|tel:)/i.test(url)) url = "https://" + url;
      linkURL.value = url;
      // empty, or still not an address
      if (!linkURL.checkValidity()) {
        linkError.hidden = false;
        linkURL.setAttribute("aria-invalid", "true");
        linkURL.focus();
        return;
      }
      var text = linkText.value.trim() || url;
      closeBubble();
      if (editing) selectEditing();
      else restore();
      var s = document.getSelection();
      if (!s.isCollapsed && s.toString() === text) {
        // the same words keep their bold or italic
        document.execCommand("createLink", false, url);
      } else {
        document.execCommand("insertHTML", false, '<a href="' + escapeHTML(url) + '">' + escapeHTML(text) + "</a>");
      }
    };

    // the pictures go in as they are, only a blob address until the note is saved
    var insertImages = function (files) {
      restore();
      files.forEach(function (file) {
        images.push({ file: file, url: URL.createObjectURL(file) });
        var i = images.length - 1;
        document.execCommand("insertHTML", false, '<img src="' + images[i].url + '" data-attachment="' + i + '" alt="' + escapeHTML(file.name) + '">');
      });
    };

    var run = function (b) {
      var cmd = b.dataset.cmd;
      if (cmd === "link") {
        openLink();
        return;
      }
      if (cmd === "image") {
        picker.click();
        return;
      }
      restore();
      if (cmd === "formatBlock") {
        // a second tap turns the heading or quote back into a paragraph
        document.execCommand("formatBlock", false, isOn(editor, b) ? "p" : b.dataset.value);
      } else {
        document.execCommand(cmd);
      }
      // a style switched on for the next text moves no cursor, so no selectionchange says so
      refreshPressed(editor);
    };

    // the formatted note is written back as markdown only when it is needed, a long note
    // would otherwise be converted on every key
    var dirty = false;
    var writeBack = function () {
      if (!dirty) return;
      raw.value = turndown.turndown(editor.innerHTML);
      dirty = false;
    };
    // what typed at the start of a plain paragraph turns it into what the tool of the same name does
    var typed = { "# ": ["formatBlock", "h2"], "> ": ["formatBlock", "blockquote"], "- ": ["insertUnorderedList"], "* ": ["insertUnorderedList"], "1. ": ["insertOrderedList"] };
    editor.addEventListener("input", function (e) {
      dirty = true;
      var s = document.getSelection();
      if (e.inputType !== "insertText" || e.isComposing || !/^[  ]$/.test(e.data) || !s.rangeCount || !s.isCollapsed) return;
      var node = s.anchorNode.nodeType === 1 ? s.anchorNode : s.anchorNode.parentElement;
      if (node.closest("li, h1, h2, h3, h4, h5, h6, blockquote, pre")) return;
      var block = node.closest("p, div");
      var range = document.createRange();
      range.setStart(block && editor.contains(block) ? block : editor, 0);
      range.setEnd(s.anchorNode, s.anchorOffset);
      var cmd = typed[range.toString().replace(/ /g, " ")];
      if (!cmd) return;
      // as edits of their own, so undo brings the typed marker back
      s.removeAllRanges();
      s.addRange(range);
      document.execCommand("delete");
      document.execCommand(cmd[0], false, cmd[1]);
      refreshPressed(editor);
    });
    // htmx reads the form before a submit listener would run
    document.getElementById("note-form").addEventListener("htmx:configRequest", function (e) {
      if (!editor.hidden) writeBack();
      // only the images still in the text are sent, numbered from 0 as the server counts the files
      var kept = [];
      e.detail.parameters.body = raw.value.replace(/\]\(attachment:(\d+)\)/g, function (m, n) {
        var image = images[n];
        if (!image) return m;
        if (kept.indexOf(image) < 0) kept.push(image);
        return "](attachment:" + kept.indexOf(image) + ")";
      });
      // the server would refuse the save and the text with it, so say so here and send nothing
      var limits = imagesError.dataset;
      var problem = "";
      if (kept.length > Number(limits.maxImages)) problem = limits.tooMany;
      else if (
        kept.some(function (image) {
          return !image.file.type.startsWith("image/");
        })
      )
        problem = limits.notImage;
      else if (
        kept.some(function (image) {
          return image.file.size > Number(limits.maxSize);
        })
      )
        problem = limits.tooLarge;
      imagesError.hidden = !problem;
      imagesError.querySelector("span").textContent = problem;
      if (problem) {
        e.preventDefault();
        return;
      }
      kept.forEach(function (image) {
        e.detail.formData.append("image", image.file, image.file.name);
      });
    });

    // the tools from the keyboard, handled here: Firefox would open its bookmarks on Ctrl+B
    // a Mac keeps Ctrl+B and Ctrl+K as its own text keys
    var shortcuts = { b: "bold", i: "italic", k: "link" };
    editor.addEventListener("keydown", function (e) {
      var cmd = shortcuts[e.key.toLowerCase()];
      if ((isMac ? e.metaKey : e.ctrlKey) && !e.shiftKey && !e.altKey && cmd) {
        e.preventDefault();
        // the tools restore the last selection seen, a quick key can come before selectionchange
        var s = document.getSelection();
        if (s.rangeCount) noteSelection = s.getRangeAt(0);
        tools.querySelector('[data-cmd="' + cmd + '"]').click();
      }
    });

    // a click on a link opens its text and address to change, a drag across it only selects;
    // the link itself is never followed from here
    editor.addEventListener("click", function (e) {
      var a = e.target.closest("a");
      if (!a || !editor.contains(a)) return;
      e.preventDefault();
      var s = document.getSelection();
      if (!s.rangeCount || !s.isCollapsed) return;
      noteSelection = s.getRangeAt(0);
      openLink();
    });

    // a web page's styles and pictures stay behind, only its text comes along; a picture on the
    // clipboard without text (a screenshot) goes in, Word and Excel put a picture of the text next to the text
    editor.addEventListener("paste", function (e) {
      e.preventDefault();
      var data = e.clipboardData;
      var files = Array.from(data.files).filter(function (f) {
        return f.type.startsWith("image/");
      });
      if (!files.length || data.types.includes("text/plain")) {
        document.execCommand("insertText", false, data.getData("text/plain"));
        return;
      }
      insertImages(pastedFiles(files));
    });

    picker.addEventListener("change", function () {
      var files = Array.from(picker.files);
      var pictures = files.filter(function (f) {
        return f.type.startsWith("image/");
      });
      // "All files" in the picker still allows anything, say so now rather than on save
      if (pictures.length < files.length) {
        imagesError.hidden = false;
        imagesError.querySelector("span").textContent = imagesError.dataset.notImage;
      }
      insertImages(pictures);
      picker.value = "";
    });
    editor.addEventListener("emoji-insert", function (e) {
      restore();
      document.execCommand("insertText", false, e.detail.emoji);
    });

    commands.forEach(function (b) {
      // a tap keeps the selection and the phone keyboard in the editor
      b.addEventListener("pointerdown", function (e) {
        e.preventDefault();
      });
      b.addEventListener("click", function () {
        run(b);
      });
    });

    linkAdd.addEventListener("click", addLink);
    linkRemove.addEventListener("click", function () {
      closeBubble();
      selectEditing();
      document.execCommand("unlink");
    });
    linkRow.querySelector("[data-link-cancel]").addEventListener("click", function () {
      closeBubble();
      restore();
    });
    linkURL.addEventListener("input", clearLinkError);
    // Enter in these would send the note
    [linkText, linkURL].forEach(function (field) {
      field.addEventListener("keydown", function (e) {
        if (e.key === "Enter") {
          e.preventDefault();
          addLink();
        }
      });
    });
    [bubble, linkRow].forEach(function (el) {
      el.addEventListener("keydown", function (e) {
        if (e.key === "Escape") {
          closeBubble();
          restore();
        }
      });
    });
    // a click anywhere else leaves the link as it was, the click itself goes where it was aimed
    document.addEventListener("pointerdown", function (e) {
      if (linkRow.isConnected && !linkRow.hidden && !linkRow.contains(e.target)) closeBubble();
    });

    markdown.addEventListener("switch-change", function (e) {
      e.preventDefault();
      if (e.detail.checked) {
        writeBack();
        show(false);
        raw.focus();
        return;
      }
      fetch(editor.dataset.render, { method: "POST", body: new URLSearchParams({ body: raw.value }) })
        .then(function (r) {
          if (!r.ok) throw new Error(r.status);
          return r.text();
        })
        .then(function (html) {
          editor.innerHTML = html;
          // the images picked before are still shown from their blob addresses
          editor.querySelectorAll('img[src^="attachment:"]').forEach(function (img) {
            var i = Number(img.getAttribute("src").slice("attachment:".length));
            if (!images[i]) return;
            img.src = images[i].url;
            img.dataset.attachment = String(i);
          });
          dirty = false;
          failed.hidden = true;
          show(true);
          editor.focus();
        })
        .catch(function () {
          failed.hidden = false;
        });
    });

    tools.hidden = false;
    show(true);
  });
}
