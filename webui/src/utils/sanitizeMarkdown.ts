export function sanitizeMarkdown(html: string) {
  const source = new DOMParser().parseFromString(html, "text/html");
  const output = document.createElement("div");
  const allowed = new Set(
    "p br hr h1 h2 h3 h4 h5 h6 blockquote ul ol li strong em b i s del code pre table thead tbody tfoot tr th td a img span div sup sub".split(
      " ",
    ),
  );
  function copy(node: Node, parent: Node) {
    if (node.nodeType === Node.TEXT_NODE) {
      parent.appendChild(document.createTextNode(node.textContent || ""));
      return;
    }
    if (!(node instanceof Element) || !allowed.has(node.tagName.toLowerCase()))
      return;
    const element = document.createElement(node.tagName.toLowerCase());
    for (const name of ["title", "alt"]) {
      if (node.hasAttribute(name))
        element.setAttribute(name, node.getAttribute(name) || "");
    }
    const attribute =
      node.tagName === "IMG" ? "src" : node.tagName === "A" ? "href" : "";
    const value = attribute ? node.getAttribute(attribute) || "" : "";
    const isImage = node.tagName === "IMG";
    if (
      (isImage && /^(https?:\/\/|\/)/i.test(value)) ||
      (!isImage && /^https?:\/\//i.test(value))
    ) {
      element.setAttribute(attribute, value);
    }
    if (node.tagName === "A") {
      element.setAttribute("target", "_blank");
      element.setAttribute("rel", "noopener noreferrer");
    }
    for (const child of Array.from(node.childNodes)) copy(child, element);
    parent.appendChild(element);
  }
  for (const child of Array.from(source.body.childNodes)) copy(child, output);
  return output.innerHTML;
}
