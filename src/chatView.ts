import { App, ItemView, WorkspaceLeaf, Notice, setIcon } from "obsidian";
import ObsidianRAGPlugin from "./main";

export const RAG_CHAT_VIEW_TYPE = "obsidian-rag-chat-view";

export class RAGChatView extends ItemView {
	private plugin: ObsidianRAGPlugin;
	private history: { role: "system" | "user" | "assistant"; content: string }[] = [];
	private messagesContainer: HTMLElement | null = null;
	private emptyStateEl: HTMLElement | null = null;

	constructor(leaf: WorkspaceLeaf, app: App, plugin: ObsidianRAGPlugin) {
		super(leaf);
		this.app = app;
		this.plugin = plugin;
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
		// Reset state when the view is opened.
		this.history = [];
		this.messagesContainer = null;
		this.emptyStateEl = null;

		const container = this.containerEl;
		container.empty();

		const root = container.createDiv({ cls: "rag-chat-view" });

		const header = root.createDiv({ cls: "rag-chat-header" });
		header.createEl("h2", { text: "Obsidian RAG Chat" });

		const headerActions = header.createDiv({ cls: "rag-chat-header-actions" });
		const newChatButton = headerActions.createEl("button", {
			cls: "rag-chat-new-chat-button",
			attr: { "aria-label": "Start new chat" },
		});
		setIcon(newChatButton, "plus");
		newChatButton.addEventListener("click", () => {
			this.startNewChat();
		});

		const body = root.createDiv({ cls: "rag-chat-body" });

		const messages = body.createDiv({ cls: "rag-chat-messages" });
		this.messagesContainer = messages;

		const emptyState = messages.createDiv({ cls: "rag-chat-empty" });
		emptyState.createEl("p", {
			text: "No messages yet.",
		});
		this.emptyStateEl = emptyState;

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

		textarea.addEventListener("input", () => {
			sendButton.disabled = textarea.value.trim().length === 0;
		});

		sendButton.addEventListener("click", async () => {
			const text = textarea.value.trim();
			if (!text) {
				return;
			}
			textarea.value = "";
			sendButton.disabled = true;

			this.appendMessage(messages, "user", text);
			this.history.push({ role: "user", content: text });
			if (this.emptyStateEl) {
				this.emptyStateEl.detach();
				this.emptyStateEl = null;
			}

			try {
				await this.sendToBackend(text, messages);
			} catch (err) {
				console.error(err);
				new Notice("Error contacting backend. See console for details.");
			} finally {
				sendButton.disabled = false;
			}
		});

		inputArea.createDiv({ cls: "rag-chat-bottom-spacer" });
	}

	async onClose() {
		this.history = [];
		this.messagesContainer = null;
		this.emptyStateEl = null;
		this.containerEl.empty();
	}

	private appendMessage(container: HTMLElement, role: "user" | "assistant", text: string) {
		const messageEl = container.createDiv({
			cls: `rag-chat-message rag-chat-message-${role}`,
		});

		const bubble = messageEl.createDiv({
			cls: "rag-chat-message-bubble",
		});

		bubble.setText(text);
		container.scrollTop = container.scrollHeight;
	}

	private async sendToBackend(prompt: string, messagesContainer: HTMLElement) {
		const backendUrl = this.plugin.settings.backendUrl?.replace(/\/+$/, "");
		if (!backendUrl) {
			new Notice("Backend URL is not configured.");
			return;
		}

		const response = await fetch(`${backendUrl}/chat`, {
			method: "POST",
			headers: {
				"Content-Type": "application/json",
			},
			body: JSON.stringify({
				message: prompt,
				history: this.history,
				model: this.plugin.settings.model,
			}),
		});

		if (!response.ok || !response.body) {
			throw new Error(`Backend error: ${response.status} ${response.statusText}`);
		}

		const assistantEl = messagesContainer.createDiv({
			cls: "rag-chat-message rag-chat-message-assistant",
		});
		const bubble = assistantEl.createDiv({
			cls: "rag-chat-message-bubble",
		});

		const reader = response.body.getReader();
		const decoder = new TextDecoder("utf-8");
		let buffer = "";

		while (true) {
			const { done, value } = await reader.read();
			if (done) break;
			buffer += decoder.decode(value, { stream: true });
			bubble.setText(buffer);
			messagesContainer.scrollTop = messagesContainer.scrollHeight;
		}

		// Final flush
		buffer += decoder.decode(undefined, { stream: false });
		if (buffer.length > 0) {
			bubble.setText(buffer);
		}

		if (buffer.trim().length > 0) {
			this.history.push({ role: "assistant", content: buffer });
		}
	}

	private startNewChat() {
		this.history = [];

		if (!this.messagesContainer) {
			return;
		}

		this.messagesContainer.empty();

		const emptyState = this.messagesContainer.createDiv({ cls: "rag-chat-empty" });
		emptyState.createEl("p", {
			text: "No messages yet.",
		});
		this.emptyStateEl = emptyState;
	}
}

