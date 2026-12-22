import { Node, mergeAttributes } from "@tiptap/core";
import Image from "@tiptap/extension-image";
import { getStrings } from "../../lib/i18n.svelte";

function formatFileSize(bytes: number): string {
  if (!bytes || bytes <= 0) return "";
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

export const JourneyImage = Image.extend({
  addAttributes() {
    return {
      ...this.parent?.(),
      size: {
        default: "medium",
        parseHTML: (el) => el.getAttribute("data-size") || "medium",
        renderHTML: (attrs) => ({ "data-size": attrs.size || "medium" }),
      },
      caption: {
        default: "",
        parseHTML: (el) => el.getAttribute("data-caption") || "",
        renderHTML: (attrs) =>
          attrs.caption ? { "data-caption": attrs.caption } : {},
      },
    };
  },

  addNodeView() {
    return ({ node, editor, getPos }) => {
      const figure = document.createElement("figure");
      figure.className = "journey-image-figure";
      figure.setAttribute("data-size", node.attrs.size || "medium");
      figure.contentEditable = "false";

      const frame = document.createElement("div");
      frame.className = "journey-image-frame";

      const img = document.createElement("img");
      img.src = node.attrs.src || "";
      img.alt = node.attrs.caption || node.attrs.alt || "";
      img.draggable = false;

      const controls = document.createElement("div");
      controls.className = "journey-image-controls";

      const labels = getStrings().editor;
      const sizeButtons: Array<{ key: "small" | "medium" | "full"; label: string; btn: HTMLButtonElement }> = [
        { key: "small", label: labels.imageSizes.small, btn: document.createElement("button") },
        { key: "medium", label: labels.imageSizes.medium, btn: document.createElement("button") },
        { key: "full", label: labels.imageSizes.full, btn: document.createElement("button") },
      ];

      const syncSizeButtons = (activeSize: string) => {
        figure.setAttribute("data-size", activeSize);
        for (const item of sizeButtons) {
          item.btn.classList.toggle("active", item.key === activeSize);
        }
      };

      for (const item of sizeButtons) {
        item.btn.type = "button";
        item.btn.className = "journey-image-btn";
        item.btn.textContent = item.label;
        item.btn.addEventListener("mousedown", (e) => {
          e.preventDefault();
          const pos = typeof getPos === "function" ? getPos() : undefined;
          if (pos === undefined) return;
          editor.view.dispatch(
            editor.view.state.tr.setNodeMarkup(pos, undefined, {
              ...node.attrs,
              size: item.key,
            })
          );
        });
        controls.appendChild(item.btn);
      }

      const removeBtn = document.createElement("button");
      removeBtn.type = "button";
      removeBtn.className = "journey-image-btn danger";
      removeBtn.textContent = "×";
      removeBtn.title = "Remove image";
      removeBtn.addEventListener("mousedown", (e) => {
        e.preventDefault();
        const pos = typeof getPos === "function" ? getPos() : undefined;
        if (pos === undefined) return;
        editor.view.dispatch(editor.view.state.tr.delete(pos, pos + node.nodeSize));
      });
      controls.appendChild(removeBtn);

      frame.appendChild(img);
      frame.appendChild(controls);

      const captionInput = document.createElement("input");
      captionInput.type = "text";
      captionInput.className = "journey-image-caption";
      captionInput.placeholder = labels.imageCaptionPlaceholder;
      captionInput.value = node.attrs.caption || "";
      captionInput.addEventListener("input", () => {
        const pos = typeof getPos === "function" ? getPos() : undefined;
        if (pos === undefined) return;
        editor.view.dispatch(
          editor.view.state.tr.setNodeMarkup(pos, undefined, {
            ...node.attrs,
            caption: captionInput.value,
          })
        );
      });
      captionInput.addEventListener("keydown", (e) => {
        e.stopPropagation();
      });

      figure.appendChild(frame);
      figure.appendChild(captionInput);
      syncSizeButtons(node.attrs.size || "medium");

      return {
        dom: figure,
        update(updatedNode) {
          if (updatedNode.type !== node.type) return false;
          node = updatedNode;
          if (img.src !== (updatedNode.attrs.src || "")) {
            img.src = updatedNode.attrs.src || "";
          }
          syncSizeButtons(updatedNode.attrs.size || "medium");
          if (
            document.activeElement !== captionInput &&
            captionInput.value !== (updatedNode.attrs.caption || "")
          ) {
            captionInput.value = updatedNode.attrs.caption || "";
          }
          return true;
        },
        stopEvent(event) {
          return event.target === captionInput;
        },
      };
    };
  },
});

export interface JourneyAttachmentAttrs {
  filename: string;
  originalName: string;
  url: string;
  mimeType: string;
  size: number;
}

declare module "@tiptap/core" {
  interface Commands<ReturnType> {
    journeyAttachment: {
      insertAttachment: (attrs: JourneyAttachmentAttrs) => ReturnType;
    };
  }
}

export function createJourneyAttachment(onOpen: (filename: string) => void) {
  return Node.create({
    name: "journeyAttachment",
    group: "block",
    atom: true,
    draggable: true,

    addAttributes() {
      return {
        filename: { default: "" },
        originalName: { default: "" },
        url: { default: "" },
        mimeType: { default: "" },
        size: { default: 0 },
      };
    },

    parseHTML() {
      return [
        {
          tag: 'div[data-type="journey-attachment"]',
          getAttrs: (el) => {
            if (typeof el === "string") return {};
            return {
              filename: el.getAttribute("data-filename") || "",
              originalName: el.getAttribute("data-original-name") || "",
              url: el.getAttribute("data-url") || "",
              mimeType: el.getAttribute("data-mime-type") || "",
              size: Number(el.getAttribute("data-size") || 0),
            };
          },
        },
      ];
    },

    renderHTML({ HTMLAttributes }) {
      return [
        "div",
        mergeAttributes(HTMLAttributes, {
          "data-type": "journey-attachment",
          "data-filename": HTMLAttributes.filename,
          "data-original-name": HTMLAttributes.originalName,
          "data-url": HTMLAttributes.url,
          "data-mime-type": HTMLAttributes.mimeType,
          "data-size": String(HTMLAttributes.size || 0),
        }),
      ];
    },

    addCommands() {
      return {
        insertAttachment:
          (attrs: JourneyAttachmentAttrs) =>
          ({ commands }) => {
            return commands.insertContent({
              type: this.name,
              attrs,
            });
          },
      };
    },

    addNodeView() {
      return ({ node, editor, getPos }) => {
        const card = document.createElement("div");
        card.className = "journey-attachment-card";
        card.contentEditable = "false";

        const openBtn = document.createElement("button");
        openBtn.type = "button";
        openBtn.className = "journey-attachment-open";

        const icon = document.createElement("span");
        icon.textContent = "📎";
        icon.style.fontSize = "15px";

        const meta = document.createElement("div");
        meta.style.minWidth = "0";

        const labels = getStrings().editor;
        const nameEl = document.createElement("div");
        nameEl.className = "journey-attachment-name";
        nameEl.textContent =
          node.attrs.originalName || node.attrs.filename || labels.attachmentDefaultName;

        const sizeEl = document.createElement("div");
        sizeEl.className = "journey-attachment-size";
        sizeEl.textContent = [formatFileSize(node.attrs.size), labels.attachmentClickToOpen]
          .filter(Boolean)
          .join(" · ");

        meta.appendChild(nameEl);
        meta.appendChild(sizeEl);
        openBtn.appendChild(icon);
        openBtn.appendChild(meta);

        openBtn.addEventListener("click", (e) => {
          e.preventDefault();
          if (node.attrs.filename) {
            onOpen(node.attrs.filename);
          }
        });

        const removeBtn = document.createElement("button");
        removeBtn.type = "button";
        removeBtn.className = "journey-attachment-remove";
        removeBtn.textContent = "×";
        removeBtn.title = "Remove attachment";
        removeBtn.addEventListener("mousedown", (e) => {
          e.preventDefault();
          const pos = typeof getPos === "function" ? getPos() : undefined;
          if (pos === undefined) return;
          editor.view.dispatch(editor.view.state.tr.delete(pos, pos + node.nodeSize));
        });

        card.appendChild(openBtn);
        card.appendChild(removeBtn);

        return {
          dom: card,
          update(updatedNode) {
            if (updatedNode.type !== node.type) return false;
            node = updatedNode;
            const nextLabels = getStrings().editor;
            nameEl.textContent =
              updatedNode.attrs.originalName ||
              updatedNode.attrs.filename ||
              nextLabels.attachmentDefaultName;
            sizeEl.textContent = [
              formatFileSize(updatedNode.attrs.size),
              nextLabels.attachmentClickToOpen,
            ]
              .filter(Boolean)
              .join(" · ");
            return true;
          },
        };
      };
    },
  });
}
