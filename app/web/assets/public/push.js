// registers the service worker (web/assets/pwa/sw.js) on every page, and drives
// the notification switch [data-push] and the logout form [data-push-logout];
// paths come from self.ROUTES (/routes.js, loaded before this file)
(() => {
  // null without a worker (e.g. a private window) or when it cannot be registered (e.g. an
  // untrusted certificate), then there is no push
  const ready =
    "serviceWorker" in navigator
      ? navigator.serviceWorker
          .register(ROUTES.serviceWorker)
          .then(() => navigator.serviceWorker.ready)
          .catch((err) => {
            console.warn("service worker not registered", err);
            return null;
          })
      : Promise.resolve(null);
  const supported = "PushManager" in window && "Notification" in window;

  const post = (path, body) =>
    fetch(path, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });

  // applicationServerKey takes bytes, the server gives base64url
  const keyBytes = (key) => {
    const b64 = key.replace(/-/g, "+").replace(/_/g, "/");
    return Uint8Array.from(atob(b64 + "=".repeat((4 - (b64.length % 4)) % 4)), (c) => c.charCodeAt(0));
  };

  const unsubscribe = async () => {
    const reg = await ready;
    if (!reg) {
      return;
    }
    const sub = await reg.pushManager.getSubscription();
    if (sub) {
      await post(ROUTES.pushUnsubscribe, { endpoint: sub.endpoint });
      await sub.unsubscribe();
    }
  };

  const setup = async (box) => {
    const key = box.dataset.vapidKey;
    const toggle = box.querySelector('[data-slot="switch"] + input');
    const hint = box.querySelector("[data-push-hint]");
    const show = (text) => {
      hint.textContent = text;
      hint.hidden = !text;
    };
    if (!key) {
      return;
    }
    // without a switch only the reason is left, and nothing to choose below it
    const explain = (text) => {
      box.hidden = false;
      toggle.closest("label").hidden = true;
      show(text);
      const kinds = document.getElementById("notification-kinds");
      if (kinds) {
        kinds.hidden = true;
      }
    };
    // before waiting for the worker, whose install may never finish
    if (!supported && "serviceWorker" in navigator) {
      // iOS only has push in an app added to the home screen
      explain(box.dataset.install);
      return;
    }
    const reg = await ready;
    if (!reg) {
      explain(box.dataset.unsupported);
      return;
    }
    const render = async () => {
      const subscribed = (await reg.pushManager.getSubscription()) !== null;
      toggle.checked = subscribed;
      // switch.js paints from this event
      toggle.dispatchEvent(new Event("change", { bubbles: true }));
      show(Notification.permission === "denied" ? box.dataset.denied : "");
      // the kinds follow the cookie the server sets with the subscription, so a switch or a
      // device the server did not know yet shows up here as a block of the wrong state
      const kinds = document.getElementById("notification-kinds");
      if (kinds && box.dataset.kindsUrl && (kinds.dataset.deviceOn === "true") !== subscribed) {
        await htmx.ajax("GET", box.dataset.kindsUrl, { target: "#notification-kinds", swap: "outerHTML" });
      }
    };
    // a page load sends the subscription again, which sets that cookie on a device
    // subscribed before the server used it
    await resending;
    await render();
    // only now, a tap before the listener below would do nothing
    box.hidden = false;
    // change and not switch-change, a click on the label text only reaches the input
    toggle.addEventListener("change", async () => {
      // render's own change comes while it is disabled
      if (toggle.disabled) {
        return;
      }
      toggle.disabled = true;
      try {
        if (!toggle.checked) {
          await unsubscribe();
        } else if ((await Notification.requestPermission()) === "granted") {
          const sub = await reg.pushManager.subscribe({
            userVisibleOnly: true,
            applicationServerKey: keyBytes(key),
          });
          const res = await post(ROUTES.pushSubscribe, sub.toJSON());
          if (!res.ok) {
            await sub.unsubscribe();
          }
        }
      } finally {
        await render();
        toggle.disabled = false;
      }
    });
    // allowing notifications in the site settings shows here without a reload, disabled for
    // the same reason as above
    navigator.permissions
      ?.query({ name: "notifications" })
      .then((status) =>
        status.addEventListener("change", async () => {
          if (toggle.disabled) {
            return;
          }
          toggle.disabled = true;
          try {
            await render();
          } finally {
            toggle.disabled = false;
          }
        }),
      )
      .catch((err) => console.warn("notification permission not watched", err));
  };

  // the server forgets every device of a user signed out everywhere or after a password
  // change, so a signed-in page (it has the logout form) sends this device's subscription again,
  // as does the account section, which a password change swaps in place
  let resent = false;
  let resending = Promise.resolve();
  const resend = async () => {
    const reg = await ready;
    const sub = reg && (await reg.pushManager.getSubscription());
    if (sub) {
      await post(ROUTES.pushSubscribe, sub.toJSON());
    }
  };

  htmx.onLoad((root) => {
    if (supported && (root.id === "account" || (!resent && root.querySelector("form[data-push-logout]")))) {
      resent = true;
      resending = resend().catch((err) => console.warn("push subscription not sent again", err));
    }
    root.querySelectorAll("[data-push]").forEach(setup);
    // the next person signing in on this device must not get these notifications
    root.querySelectorAll("form[data-push-logout]").forEach((form) => {
      form.addEventListener("submit", (event) => {
        if (!supported || form.dataset.done) {
          return;
        }
        event.preventDefault();
        form.dataset.done = "1";
        // a stuck service worker must not keep anyone signed in
        const timeout = new Promise((resolve) => setTimeout(resolve, 3000));
        Promise.race([unsubscribe(), timeout]).finally(() => form.submit());
      });
    });
  });
})();
