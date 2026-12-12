<template>
  <div class="answer-markdown">
    <MdPreview
      :model-value="content"
      language="zh-CN"
      preview-theme="default"
      :no-mermaid="true"
      :no-katex="true"
      :sanitize="sanitize"
    />
  </div>
</template>
<script setup lang="ts">
import { MdPreview } from "md-editor-v3";
import "md-editor-v3/lib/preview.css";
defineProps<{ content: string }>();
function sanitize(html: string) {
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
</script>
<style scoped lang="scss">
.answer-markdown {
  margin-top: 12px;
  min-width: 0;
  overflow-wrap: anywhere;
  :deep(.md-editor) {
    background: transparent;
    color: var(--report-body);
  }
  :deep(.md-editor-preview-wrapper) {
    padding: 0;
  }
  :deep(.md-editor-preview) {
    font-size: 13px;
    line-height: 1.85;
  }
  :deep(.md-editor-preview h1),
  :deep(.md-editor-preview h2),
  :deep(.md-editor-preview h3),
  :deep(.md-editor-preview h4) {
    display: block;
    margin: 16px 0 8px;
    font-size: 15px;
    line-height: 1.6;
    color: var(--report-text);
  }
  :deep(.md-editor-preview p) {
    margin: 8px 0;
  }
  :deep(.md-editor-preview pre) {
    overflow-x: auto;
    white-space: pre;
  }
  :deep(.md-editor-preview img) {
    max-width: 100%;
  }
  :deep(.md-editor-preview a) {
    color: var(--report-blue);
  }
}
</style>
