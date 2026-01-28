import {App, PluginSettingTab, Setting} from "obsidian";
import ObsidianRAGPlugin from "./main";

export interface ObsidianRAGPluginSettings {
	backendUrl: string;
}

export const DEFAULT_SETTINGS: ObsidianRAGPluginSettings = {
	backendUrl: 'http://localhost:8000'
}

export class ObsidianRAGSettingTab extends PluginSettingTab {
	plugin: ObsidianRAGPlugin;

	constructor(app: App, plugin: ObsidianRAGPlugin) {
		super(app, plugin);
		this.plugin = plugin;
	}

	display(): void {
		const {containerEl} = this;

		containerEl.empty();

		new Setting(containerEl)
			.setName('Backend URL')
			.setDesc('The URL of the backend server')
			.addText(text => text
				.setPlaceholder('Enter the backend URL')
				.setValue(this.plugin.settings.backendUrl)
				.onChange(async (value) => {
					this.plugin.settings.backendUrl = value;
					await this.plugin.saveSettings();
				}));
	}
}
