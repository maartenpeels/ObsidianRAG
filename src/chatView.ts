import { App, ItemView, WorkspaceLeaf, Notice, setIcon, MarkdownRenderer } from "obsidian";
import ObsidianRAGPlugin from "./main";

export const RAG_CHAT_VIEW_TYPE = "obsidian-rag-chat-view";

export class RAGChatView extends ItemView {
	private plugin: ObsidianRAGPlugin;
	private history: { role: "system" | "user" | "assistant"; content: string }[] = [];
	private messagesContainer: HTMLElement | null = null;
	private emptyStateEl: HTMLElement | null = null;
	private isStreaming = false;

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
			if (this.isStreaming) {
				return;
			}
			sendButton.disabled = textarea.value.trim().length === 0;
		});

		const sendMessage = async () => {
			if (this.isStreaming) {
				return;
			}

			const text = textarea.value.trim();
			if (!text) {
				return;
			}

			this.isStreaming = true;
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
				this.isStreaming = false;
				sendButton.disabled = textarea.value.trim().length === 0;
			}
		};

		sendButton.addEventListener("click", () => {
			void sendMessage();
		});

		textarea.addEventListener("keydown", (event: KeyboardEvent) => {
			if ((event.metaKey || event.ctrlKey) && event.key === "Enter") {
				event.preventDefault();
				void sendMessage();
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

		const fetchPromise = fetch(`${backendUrl}/chat`, {
			method: "POST",
			headers: {
				"Content-Type": "application/json",
			},
			body: JSON.stringify({
				message: prompt,
				history: this.history,
			}),
		});

		const assistantEl = messagesContainer.createDiv({
			cls: "rag-chat-message rag-chat-message-assistant rag-chat-message-loading",
		});
		const bubble = assistantEl.createDiv({
			cls: "rag-chat-message-bubble rag-chat-message-bubble-loading",
		});
		const spinner = bubble.createDiv({
			cls: "rag-chat-spinner",
		});
		const loadingText = bubble.createDiv({
			cls: "rag-chat-loading-text",
			text: "Thinking…",
		});
		messagesContainer.scrollTop = messagesContainer.scrollHeight;

		const response = await fetchPromise;
		if (!response.ok || !response.body) {
			throw new Error(`Backend error: ${response.status} ${response.statusText}`);
		}

		const reader = response.body.getReader();
		const decoder = new TextDecoder("utf-8");
		let buffer = "";

		while (true) {
			const { done, value } = await reader.read();
			if (done) break;
			buffer += decoder.decode(value, { stream: true });
			messagesContainer.scrollTop = messagesContainer.scrollHeight;
		}

		buffer += decoder.decode(undefined, { stream: false });

		if (buffer.trim().length > 0) {
			assistantEl.removeClass("rag-chat-message-loading");
			bubble.removeClass("rag-chat-message-bubble-loading");
			bubble.empty();

			const activeFile = this.app.workspace.getActiveFile();
			const sourcePath = activeFile?.path ?? "";

			await MarkdownRenderer.renderMarkdown(buffer, bubble, sourcePath, this);
			this.history.push({ role: "assistant", content: buffer });
		} else {
            spinner.detach();
            loadingText.setText("No response received from the model.");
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

