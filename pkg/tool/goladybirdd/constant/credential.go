package constant

const CredentialReceive = `(token, kind, first, second) => window.credentialOffers(token, kind, first, second)`
const CredentialScript = `(send) => {
  const secret = %s;
  const apply = Reflect.apply;
  const define = Object.defineProperty;
  const descriptor = Object.getOwnPropertyDescriptor;
  const attach = Element.prototype.attachShadow;
  const create = Document.prototype.createElement;
  const append = Node.prototype.appendChild;
  const detach = Element.prototype.remove;
  const setText = descriptor(Node.prototype, "textContent").set;
  const setAttribute = Element.prototype.setAttribute;
  const getAttribute = Element.prototype.getAttribute;
  const listen = EventTarget.prototype.addEventListener;
  const dispatch = EventTarget.prototype.dispatchEvent;
  const bounds = Element.prototype.getBoundingClientRect;
  const select = Document.prototype.querySelectorAll;
  const listLength = descriptor(NodeList.prototype, "length").get;
  const listItem = NodeList.prototype.item;
  const target = descriptor(Event.prototype, "target").get;
  const body = descriptor(Document.prototype, "body").get;
  const inputType = descriptor(HTMLInputElement.prototype, "type").get;
  const inputValue = descriptor(HTMLInputElement.prototype, "value").set;
  const NativeEvent = Event;
  let field = null;
  let list = null;

  function typeOf(e) {
    try {
      return apply(inputType, e, []);
    } catch (f) {
      return null;
    }
  }

  function before(password) {
    const inputs = apply(select, document, ["input"]);
    let candidate = null;

    for (let i = 0; i < apply(listLength, inputs, []); i++) {
      const e = apply(listItem, inputs, [i]);

      if (e === password) {
        return candidate;
      }

      const t = typeOf(e);

      if (t === "text" || t === "email" || t === "tel") {
        candidate = e;
      }
    }

    return null;
  }

  function set(e, value) {
    apply(inputValue, e, [value]);
    apply(dispatch, e, [new NativeEvent("input", { bubbles: true })]);
    apply(dispatch, e, [new NativeEvent("change", { bubbles: true })]);
  }

  function close() {
    if (list !== null) {
      apply(detach, list, []);
      list = null;
    }
  }

  function show(offers) {
    close();

    if (field === null || offers.length === 0) {
      return;
    }

    const r = apply(bounds, field, []);
    list = apply(create, document, ["div"]);
    apply(setAttribute, list, ["style", "position:fixed;z-index:2147483647;left:" + r.left + "px;top:" + r.bottom + "px"]);
    const root = apply(attach, list, [{ mode: "closed" }]);
    const style = apply(create, document, ["style"]);
    apply(setText, style, ["button{display:block;min-width:16em;padding:0.4em 0.6em;text-align:left;font:inherit;cursor:pointer}"]);
    apply(append, root, [style]);

    for (let i = 0; i < offers.length; i++) {
      const b = apply(create, document, ["button"]);
      apply(setAttribute, b, ["type", "button"]);
      apply(setAttribute, b, ["data-offer", "" + i]);
      apply(setText, b, [offers[i][0] + " · " + offers[i][1]]);
      apply(append, root, [b]);
    }

    apply(listen, root, ["click", (e) => {
      const offer = apply(getAttribute, apply(target, e, []), ["data-offer"]);

      if (offer !== null) {
        send('{"kind":"fill","offer":' + offer + ',"trusted":' + (e.isTrusted === true) + '}');
      }
    }]);
    apply(append, apply(body, document, []), [list]);
  }

  function receive(token, kind, first, second) {
    if (token !== secret) {
      return "refused";
    }

    if (kind === "offers") {
      show(first);

      return "shown";
    }

    if (kind === "fill" && field !== null) {
      const user = before(field);

      if (user !== null && first !== "") {
        set(user, first);
      }

      set(field, second);
      close();

      return "filled";
    }

    return "refused";
  }

  define(window, "credentialOffers", { value: receive, writable: false, configurable: false, enumerable: false });
  apply(listen, window, ["focusin", (e) => {
    const t = apply(target, e, []);

    if (typeOf(t) === "password" && (t !== field || list === null)) {
      field = t;
      send('{"kind":"offers"}');
    }
  }, true]);
}`
