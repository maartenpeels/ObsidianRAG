import {App, Modal, Notice, Plugin} from 'obsidian';
import {DEFAULT_SETTINGS, ObsidianRAGPluginSettings, ObsidianRAGSettingTab} from "./settings";

export default class ObsidianRAGPlugin extends Plugin {
	settings: ObsidianRAGPluginSettings;

	async onload() {
		await this.loadSettings();

		// This creates an icon in the left ribbon.
		this.addRibbonIcon('chat', 'Obsidian RAG', (evt: MouseEvent) => {
			// Called when the user clicks the icon.
			new Notice('Obsidian RAG Plugin');
		});

		// This adds a status bar item to the bottom of the app.
		const statusBarItemEl = this.addStatusBarItem();
		statusBarItemEl.setText('Obsidian RAG Plugin');

		// This adds a simple command that can be triggered anywhere
		this.addCommand({
			id: 'open-obsidian-rag-modal',
			name: 'Open Obsidian RAG Modal',
			callback: () => {
				new ObsidianRAGModal(this.app).open();
			}
		});

		// This adds a settings tab so the user can configure various aspects of the plugin
		this.addSettingTab(new ObsidianRAGSettingTab(this.app, this));
	}

	onunload() {
	}

	async loadSettings() {
		this.settings = Object.assign({}, DEFAULT_SETTINGS, await this.loadData() as Partial<ObsidianRAGPluginSettings>);
	}

	async saveSettings() {
		await this.saveData(this.settings);
	}
}

class ObsidianRAGModal extends Modal {
	constructor(app: App) {
		super(app);
	}

	onOpen() {
		let {contentEl} = this;
		contentEl.setText('Obsidian RAG Plugin');
	}

	onClose() {
		const {contentEl} = this;
		contentEl.empty();
	}
}
