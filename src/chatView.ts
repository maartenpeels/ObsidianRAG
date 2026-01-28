import { ItemView, WorkspaceLeaf } from "obsidian";

export const RAG_CHAT_VIEW_TYPE = "obsidian-rag-chat-view";

export class RAGChatView extends ItemView {
	constructor(leaf: WorkspaceLeaf) {
		super(leaf);
	}

	getViewType(): string {
		return RAG_CHAT_VIEW_TYPE;
	}

	getDisplayText(): string {
		return "RAG Chat";
	}

	getIcon(): string {
		return "lucide-brain";
	}

	async onOpen() {
		const container = this.containerEl;
		container.empty();

		const root = container.createDiv({ cls: "rag-chat-view" });

		const header = root.createDiv({ cls: "rag-chat-header" });
		header.createEl("h2", { text: "Obsidian RAG Chat" });

		const body = root.createDiv({ cls: "rag-chat-body" });

		const messages = body.createDiv({ cls: "rag-chat-messages" });
		const emptyState = messages.createDiv({ cls: "rag-chat-empty" });
		emptyState.createEl("p", {
			text: "No messages yet.",
		});

		const inputArea = body.createDiv({ cls: "rag-chat-input-area" });

		const textarea = inputArea.createEl("textarea", {
			cls: "rag-chat-input",
			placeholder: "Type a message to your RAG assistant...",
		});
		textarea.rows = 6;

		const controls = inputArea.createDiv({ cls: "rag-chat-controls" });
		const sendButton = controls.createEl("button", {
			text: "Send",
			cls: "rag-chat-send-button",
		});
		sendButton.disabled = true;

        inputArea.createDiv({ cls: "rag-chat-bottom-spacer" });
	}

	async onClose() {
		this.containerEl.empty();
	}
}

