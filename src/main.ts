import { App, Plugin, WorkspaceLeaf } from 'obsidian';
import { DEFAULT_SETTINGS, ObsidianRAGPluginSettings, ObsidianRAGSettingTab } from "./settings";
import { RAGChatView, RAG_CHAT_VIEW_TYPE } from "./chatView";

export default class ObsidianRAGPlugin extends Plugin {
	settings: ObsidianRAGPluginSettings;

	async onload() {
		await this.loadSettings();

		this.registerView(
			RAG_CHAT_VIEW_TYPE,
			(leaf: WorkspaceLeaf) => new RAGChatView(leaf, this.app as App, this),
		);

		this.app.workspace.onLayoutReady(() => {
			this.activateChatView();
		});

		this.addSettingTab(new ObsidianRAGSettingTab(this.app, this));
	}

	onunload() {
	}

	private async activateChatView() {
		const {workspace} = this.app;

		let leaf = workspace.getLeavesOfType(RAG_CHAT_VIEW_TYPE)[0];
		if (!leaf) {
			leaf = workspace.getRightLeaf(false) as WorkspaceLeaf | undefined;
			if (!leaf) {
				return;
			}
			await leaf.setViewState({
				type: RAG_CHAT_VIEW_TYPE,
				active: true,
			});
		}

		workspace.revealLeaf(leaf);
	}

	async loadSettings() {
		this.settings = Object.assign({}, DEFAULT_SETTINGS, await this.loadData() as Partial<ObsidianRAGPluginSettings>);
	}

	async saveSettings() {
		await this.saveData(this.settings);
	}
}
