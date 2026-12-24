<script lang="ts">
	import Button from './button.svelte';
	import TextInput from './text-input.svelte';

	let { onupload, onurl, onclose }: {
		onupload: (bytes: Uint8Array) => void
		onurl: (url: string) => void
		onclose: () => void
	} = $props();

	let view = $state<"options" | "url">("options");
	let urlValue = $state("");
	let fileInput: HTMLInputElement | undefined = $state(undefined);

	function fileChanged() {
		const files = fileInput?.files;
		if (!files || files.length == 0) {
			// user cancelled the file dialog; stay on the options view
			return;
		}

		files[0].arrayBuffer().then(b => {
			onupload(new Uint8Array(b));
			if (fileInput) {
				fileInput.value = "";
			}
		});
	}
</script>

<div class="top-0 left-0 absolute w-screen h-screen bg-black/50 z-20">
	<div class="w-full h-full flex flex-row justify-center items-center">
		<div class="rounded-xl shadow-md w-1/3 h-100 bg-white relative flex flex-col p-6">
			<button class="absolute top-2 left-2 w-7 h-7 flex items-center justify-center rounded-full bg-gray-200 hover:bg-gray-300 active:bg-gray-400 text-gray-700" onclick={onclose} aria-label="Close">✕</button>
			{#if view == "options"}
			<div class="flex flex-col items-center justify-center gap-4 flex-1">
				<Button onclick={() => fileInput?.click()}>Upload Image</Button>
				<Button onclick={() => view = "url"}>Set Image URL</Button>
			</div>
			{:else}
			<div class="flex flex-col items-center justify-center gap-4 flex-1">
				<TextInput classes="w-full" bind:value={urlValue}></TextInput>
				<div class="flex flex-row gap-2">
					<Button onclick={() => onurl(urlValue)}>OK</Button>
					<Button onclick={() => { urlValue = ""; view = "options"; }}>Cancel</Button>
				</div>
			</div>
			{/if}
			<input class="hidden" type="file" accept="image/png" bind:this={fileInput} onchange={fileChanged} />
		</div>
	</div>
</div>