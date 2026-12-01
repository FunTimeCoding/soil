package constant

const Style = `
	.discord-layout {
		--rail-background: #121214;
		--channel-background: #1a1a1e;
		--chat-background: #202024;
		--hover-background: rgba(151, 151, 159, 0.12);
		--selected-background: rgba(151, 151, 159, 0.2);
		--channel-color: #81828a;
		--strong-color: #fbfbfb;
		display: grid;
		grid-template-columns: 72px 240px 1fr;
		min-height: 0;
	}
	.guild-rail {
		background: var(--rail-background);
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 0.5rem;
		padding: 0.75rem 0;
		overflow-y: auto;
	}
	.guild-pill {
		width: 48px;
		height: 48px;
		flex: none;
		border-radius: 50%;
		overflow: hidden;
		display: flex;
		align-items: center;
		justify-content: center;
		background: var(--pico-card-background-color);
		color: var(--pico-color);
		font-weight: 600;
		text-decoration: none;
	}
	.guild-pill:hover,
	.guild-pill[aria-current] {
		border-radius: 16px;
		background: var(--pico-primary);
		color: var(--pico-primary-inverse);
	}
	.guild-pill img {
		width: 100%;
		height: 100%;
	}
	.channel-list {
		background: var(--channel-background);
		padding: 0.5rem;
		overflow-y: auto;
	}
	.channel-category {
		margin: 1rem 0.5rem 0.25rem;
		font-size: 0.8rem;
		font-weight: 600;
		text-transform: uppercase;
		color: var(--pico-muted-color);
	}
	.channel-link {
		display: block;
		padding: 0.35rem 0.5rem;
		border-radius: 0.25rem;
		color: var(--channel-color);
		text-decoration: none;
	}
	.channel-link::before {
		content: "# ";
		opacity: 0.6;
	}
	.channel-link:hover {
		background: var(--hover-background);
		color: var(--pico-color);
	}
	.channel-link[aria-current] {
		background: var(--selected-background);
		color: var(--strong-color);
	}
	.message-panel {
		background: var(--chat-background);
		display: flex;
		flex-direction: column;
		min-height: 0;
	}
	.panel-header {
		padding: 0.75rem 1rem;
		border-bottom: 1px solid var(--rail-background);
		font-weight: 600;
		color: var(--strong-color);
	}
	.panel-placeholder {
		color: var(--pico-muted-color);
		text-align: center;
		margin-top: 40vh;
	}
	.message-list {
		flex: 1;
		display: flex;
		flex-direction: column-reverse;
		overflow-y: auto;
		padding: 1rem;
	}
	.message {
		display: grid;
		grid-template-columns: 40px 1fr;
		column-gap: 1rem;
		padding: 0.35rem 0;
	}
	.message-avatar {
		width: 40px;
		height: 40px;
		border-radius: 50%;
		grid-row: span 3;
	}
	.message-head {
		font-weight: 600;
		color: var(--strong-color);
	}
	.message-time {
		margin-left: 0.5rem;
		font-size: 0.8rem;
		font-weight: 400;
		color: var(--pico-muted-color);
	}
	.message-reply {
		font-size: 0.85rem;
		color: var(--pico-muted-color);
	}
	.message-content {
		white-space: pre-wrap;
		word-wrap: break-word;
	}
	.compose {
		padding: 0 1rem 1rem;
	}
	.compose label {
		flex: 1;
	}
	.compose .entry.inline input[type=text] {
		width: 100%;
	}
`
