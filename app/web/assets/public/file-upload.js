// a picked file is uploaded right away, its button is off until the page reloads
document.addEventListener("change", function (e) {
  if (!e.target.matches("input[data-upload-on-pick]") || !e.target.files.length) return;
  e.target.form.requestSubmit();
  e.target.closest("label").inert = true;
});

// pasted files have no name of their own, they get the time of the paste (chat and note editor)
function pastedFiles(files) {
  var now = new Date();
  var pad = function (n) {
    return String(n).padStart(2, "0");
  };
  var stamp = "screenshot-" + now.getFullYear() + "-" + pad(now.getMonth() + 1) + "-" + pad(now.getDate()) + "-" + pad(now.getHours()) + pad(now.getMinutes());
  return files.map(function (f, i) {
    var ext = f.type.split("/")[1];
    if (!ext) return f;
    return new File([f], stamp + (i ? "-" + (i + 1) : "") + "." + ext.split("+")[0], { type: f.type });
  });
}

// the back button can restore the page as it was left, mid upload
addEventListener("pageshow", function () {
  document.querySelectorAll("label:has(input[data-upload-on-pick])").forEach(function (label) {
    label.inert = false;
  });
});
