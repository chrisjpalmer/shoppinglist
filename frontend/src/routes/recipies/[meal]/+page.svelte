<script lang="ts">
  	import { type Meal, type IngredientRef, type ImageMeta, ImageMode } from '../../../gen/meal_pb';
  	import type { Ingredient } from '../../../gen/ingredient_pb';
  	import { BackendUrl, CreateShoppingListService } from '$lib/shopping_list_service';
	import Select from '../../../components/select.svelte';
	import Table from '../../../components/table.svelte';
	import Td from '../../../components/td.svelte';
	import TrHeader from '../../../components/tr-header.svelte';
	import TrTitle from '../../../components/tr-title.svelte';
	import Tr from '../../../components/tr.svelte';

	import type { PageProps } from './$types';
  	import H1 from '../../../components/h1.svelte';
  	import Button from '../../../components/button.svelte';
    import TextInput from '../../../components/text-input.svelte';
	import ImageChooser from '../../../components/image-chooser.svelte';

	let { params }: PageProps = $props();

	const client = CreateShoppingListService()

	let ingredients: Ingredient[] = $state([])
	let isEditing: boolean = $state(false)
	let meals: Meal[];
	let psuedoId = 10000

	async function refresh() {
		const gmRs = await client.getMeals({})
		meals = gmRs.meals

		const giRs = await client.getIngredients({});
		ingredients = giRs.ingredients

		await setSelectedMealId(BigInt(params.meal))
		
	}
	interface SelectedMeal {
		_meal: Meal
		id: bigint
		name: string
		recipeUrl: string
		ingredientsImageUrl: string
		previewImageUrl: string
		ingredients: SelectedMealIngredient[]
	}

	interface SelectedMealIngredient {
		id: bigint
		name: string
		number: number
		isNew: boolean
	}
	interface EditableImage {
		imageType: "preview" | "recipe"
		url: string
		fallbackUrl: string
		mode: "none" | "external" | "internal"
		externalUrl?: string
		fileBytes?: Uint8Array
	}

	let selectedMeal: SelectedMeal | null = $state(null)
	let selectedMealPristine: SelectedMeal | null = $state(null)
	let editableImages: EditableImage[] = $state([])
	let editableImagesPristine: EditableImage[] = $state([])
	let imageChooserTarget: EditableImage | null = $state(null)

	async function setSelectedMealId(id:bigint | undefined) {
		if (!id) {
			selectedMeal = null
			return
		}
			
		const meal = meals.find(m => m.id == id) || null
		if(!meal) {
			selectedMeal = null
			return
		}

		selectedMeal = toSelectedMeal(meal)
		selectedMealPristine = toSelectedMeal(meal)
		
		editableImages = [
			mapEditableImage("preview", meal.previewImage, selectedMeal.previewImageUrl, "/ramen.svg"),
			mapEditableImage("recipe", meal.ingredientsImage, selectedMeal.ingredientsImageUrl, "/carrot.svg"),
		]
		
		editableImagesPristine = [
			mapEditableImage("preview", meal.previewImage, selectedMeal.previewImageUrl, "/ramen.svg"),
			mapEditableImage("recipe", meal.ingredientsImage, selectedMeal.ingredientsImageUrl, "/carrot.svg"),
		]
	}

	function mapEditableImage(imageType: "preview" | "recipe", img: ImageMeta | undefined, url: string, fallbackUrl: string): EditableImage {
		let mode: EditableImage["mode"] = "none"
		if (img && img.mode == ImageMode.IM_INTERNAL) {
			mode = "internal"
		} else if (img && img.mode == ImageMode.IM_EXTERNAL) {
			mode = "external"
		}

		return {
			imageType,
			url,
			fallbackUrl,
			mode,
			externalUrl: img?.externalUrl,
		}
	}

	function toImageMeta(img: EditableImage | undefined): ImageMeta {
		let mode: ImageMode = ImageMode.IM_NONE

		if (!img) {
			// no editable image, keep it unset
		} else if (img.mode == "internal") {
			mode = ImageMode.IM_INTERNAL
		} else if (img.mode == "external") {
			mode = ImageMode.IM_EXTERNAL
		} else if (!!img.externalUrl) {
			// upgrade it to external if we are currently
			// set to none but an external link is provided
			mode = ImageMode.IM_EXTERNAL
		}

		return <ImageMeta>{
			$typeName: "ImageMeta",
			mode,
			externalUrl: img?.externalUrl || "",
			internalUrl: "", // set to avoid typescript errors
		}
	}

	function openImageChooser(img: EditableImage) {
		imageChooserTarget = img
	}

	function closeImageChooser() {
		imageChooserTarget = null
	}

	function imageUploaded(bytes: Uint8Array) {
		const img = imageChooserTarget
		if (!img) {
			return
		}

		img.fileBytes = bytes
		img.mode = "internal"
		img.url = URL.createObjectURL(new Blob([bytes as unknown as BlobPart], { type: "image/png" }))
		closeImageChooser()
	}

	function imageUrlSet(url: string) {
		const img = imageChooserTarget
		if (!img) {
			return
		}

		img.fileBytes = undefined
		img.externalUrl = url
		img.mode = url ? "external" : "none"
		img.url = url
		closeImageChooser()
	}

	function toSelectedMeal(meal:Meal) : SelectedMeal {
		let smig: SelectedMealIngredient[] = []

		for(const igRef of meal.ingredientRefs) {
			const ig = ingredients.find(ig => ig.id === igRef.ingredientId)
			if(!ig) {
				console.log("failed to resolve ingredient id: ", igRef.ingredientId)
				continue
			}

			smig.push({
				id: ig.id,
				name: ig.name,
				number: igRef.number,
				isNew: false,
			})
		}

		return {
			_meal: meal,
			id: meal.id,
			name: meal.name,
			recipeUrl: meal.recipeUrl,
			ingredientsImageUrl: mapImageSource(meal.ingredientsImage),
			previewImageUrl: mapImageSource(meal.previewImage),
			ingredients: smig,
		}
	}

	function mapImageSource(img:ImageMeta | undefined): string {
		if (!img || img.mode == ImageMode.IM_NONE) {
			return ''
		}

		if (img.mode == ImageMode.IM_INTERNAL) {
			return BackendUrl() + img.internalUrl
		} 
		
		return img.externalUrl
	}

	function addNewIngredient() {
		selectedMeal?.ingredients.push({id: BigInt(psuedoId), name:"", number: 1, isNew: true})
		psuedoId++
	}

	function deleteIngredient(id:bigint) {
		if(!selectedMeal) {
			console.log("trying to delete an ingredient, but no selected meal")
			return
		}
		const ing = selectedMeal.ingredients;
		ing.splice(ing.findIndex(ml => ml.id == id), 1)
	}

	async function save() {
		if(!selectedMeal) {
			console.log("tried to save a selected meal when no selected meal is set")
			return
		}

		isEditing = false

		let igRefs: IngredientRef[] = []
		for(const ig of selectedMeal.ingredients) {
			igRefs.push(<IngredientRef>{
				ingredientId: ig.id,
				number: ig.number,
			})
		}

		const previewImg = editableImages.find(i => i.imageType == "preview")
		const recipeImg = editableImages.find(i => i.imageType == "recipe")

		await client.updateMeal({
			meal: {
				id: selectedMeal.id,
				name: selectedMeal.name,
				recipeUrl: selectedMeal.recipeUrl,
				previewImage: toImageMeta(previewImg),
				ingredientsImage: toImageMeta(recipeImg),
				ingredientRefs: igRefs,
			},
		})

		if (previewImg && previewImg.mode == "internal" && !!previewImg.fileBytes) {
			// a preview image was uploaded, we need to send this to the backend
			await client.updateMealPreviewImageRequest({id: selectedMeal.id, imageBytes: previewImg.fileBytes})
		}

		if (recipeImg && recipeImg.mode == "internal" && !!recipeImg.fileBytes) {
			// an ingredients image was uploaded, we need to send this to the backend
			await client.updateMealIngredientsImageRequest({id: selectedMeal.id, imageBytes: recipeImg.fileBytes})
		}

		refresh()
	}

	function edit() {
		isEditing = true
	}

	let dirty = $derived.by(() => {
		if(!selectedMeal) {
			return false;
		}
		if(!selectedMealPristine) {
			console.log("selectedMealPristine was null but shouldnt be")
			return false;
		}

		if(selectedMeal.ingredients.length != selectedMealPristine.ingredients.length) {
			return true
		}

		if(selectedMeal.name != selectedMealPristine.name) {
			return true
		}

		if(selectedMeal.recipeUrl != selectedMealPristine.recipeUrl) {
			return true
		}

		if(editableImagesDirty()) {
			return true
		}

		for(let i = 0; i < selectedMeal.ingredients.length; i++) {
			const ig = selectedMeal.ingredients[i]
			const igprist = selectedMealPristine.ingredients[i]
			if(!ingredientsEqual(ig, igprist)) {
				return true
			}
		}
		
		return false
	})

	function editableImagesDirty() {
		for(let i = 0; i < editableImages.length; i++) {
			if (!equalEditableImage(editableImages[i], editableImagesPristine[i])) {
				return true
			}
		}

		return false
	}

	function equalEditableImage(a: EditableImage, b:EditableImage): boolean {
		if (a.mode != b.mode) {
			return false
		}

		if (a.mode == 'external') {
			if (a.externalUrl != b.externalUrl) {
				return false
			}

			return true
		}

		if (a.url != b.url) {
			return false
		}

		return true
	}

	let valid = $derived.by(() => {
		if(!selectedMeal) {
			return true;
		}

		const newIngredients = selectedMeal.ingredients.filter(ig => ig.isNew)

		for(const ning of newIngredients) {
			if(ning.id == BigInt(0)) {
				return false
			}

			if(ning.number == 0) {
				return false
			}
		}
		return true
	})

	function ingredientsEqual(a: SelectedMealIngredient, b:SelectedMealIngredient): boolean {
		if(a.id != b.id) {
			return false
		}

		if (a.isNew != b.isNew) {
			return false
		}

		if (a.name != b.name) {
			return false
		}

		if (a.number != b.number) {
			return false
		}

		return true
	}

	refresh()

</script>

<svelte:head>
	<title>{selectedMeal?.name}</title>
	<meta name="description" content="Build the recipes" />
</svelte:head>



<div class="overflow-y-auto h-full p-3 -m-3">
	{#if selectedMeal}
	
	{#if isEditing}
	<div class="flex flex-row justify-between p-2 mb-5">
		<TextInput bind:value={selectedMeal.name} classes="h-15 text-xl"></TextInput>
		{#if dirty}
		<Button disabled={!valid} classes="mr-2 w-25" onclick={() => save()}>Save</Button>
		{/if}
	</div>
	<div class="flex flex-row w-full rounded-xl shadow-md mb-5 p-5 bg-white">
		<label>Recipe URL: <TextInput classes="ml-3" bind:value={selectedMeal.recipeUrl}></TextInput></label>
	</div>
	<div class="flex flex-row flex-wrap justify-around w-full min-h-70 rounded-xl shadow-md mb-5 p-10 bg-white">
	{#each editableImages as img}
		<div class="group flex flow-col w-80 h-70 m-5 rounded-xl shadow-xl bg-white hover:border-blue-600 hover:border-3">
			<div class="relative w-full h-full">
				<div class="group-hover:opacity-30 absolute top-0 left-0 w-full h-full bg-contain bg-no-repeat bg-center" style="background-image: url({img.url || img.fallbackUrl});">
				</div>
				<div class="w-full h-full flex flex-col items-center justify-center">
					<div role="button" tabindex="0" aria-label="Choose image" class="relative group-hover:opacity-100 opacity-0 w-13 h-13 hover:bg-black/30 active:bg-black/60 bg-black/50 rounded-full cursor-pointer" onclick={() => openImageChooser(img)} onkeydown={(e) => { if (e.key == "Enter" || e.key == " ") { e.preventDefault(); openImageChooser(img); } }}>
						<div class="absolute w-full h-full p-2">
							<!-- pencil button for editable image. -->
							<div class="w-full h-full bg-contain bg-no-repeat bg-center" style="background-image: url('/pencil.svg')"></div>
						</div>
					</div>
				</div>
			</div>
		</div>
	{/each}
	</div>
	{:else}
	<div class="flex flex-row justify-between p-2 mb-5">
		<H1>{selectedMeal.name}</H1>
		<Button classes="mr-2 w-25" onclick={() => edit()}>Edit</Button>
	</div>
	<div class="flex flex-col justify-end w-full sm:h-100 h-70 rounded-xl shadow-md mb-5 bg-white bg-contain bg-no-repeat bg-center" style="background-image: url({selectedMeal.ingredientsImageUrl || "/carrot.svg"});">
		<div class="flex flex-row justify-center w-full p-2 bg-white/70">
			{#if selectedMeal.recipeUrl}
			<a class="text-blue-500" href={selectedMeal.recipeUrl} target="_blank">{selectedMeal.name}</a>
			{:else}
			<p>{selectedMeal.name}</p>
			{/if}
		</div>
	</div>
	{/if}
	<Table>
		<TrTitle>
			<Td colspan={3} title={true}>
				<div class="flex flex-row items-center justify-between">
					<p>Ingredients</p>
				</div>
			</Td>
		</TrTitle>
		<TrHeader>
			<Td header={true}>Ingredient</Td>
			<Td header={true}>Number</Td>
			{#if isEditing}
			<Td header={true}>Action</Td>
			{/if}
		</TrHeader>
		{#each selectedMeal.ingredients as ing (ing.id)}
		<Tr>
			<Td>
				{#if isEditing}
					<Select bind:value={ing.id}>
					{#each ingredients as ing}
						<option value={ing.id}>{ing.name}</option>
					{/each}
					</Select>
				{:else}
					{ing.name}
				{/if}
			</Td>
			<Td>
				{#if isEditing}
					<input class="w-12 bg-white rounded-md h-7 px-2 border-solid border-gray-500 border-1 focus:border-gray-900 focus:outline-none" bind:value={ing.number} type="number" min="1" max="20">
				{:else}
					{ing.number}
				{/if}
			</Td>
			{#if isEditing}
			<Td>
				<Button onclick={() => deleteIngredient(ing.id)}>Delete</Button>
			</Td>
			{/if}
		</Tr>
		{/each}
		{#if isEditing}
		<Tr><Td></Td><Td></Td><Td><Button onclick={addNewIngredient}>+</Button></Td></Tr>
		{/if}
	</Table>
	{/if}
</div>

{#if imageChooserTarget}
<!-- image chooser modal -->
<ImageChooser onupload={imageUploaded} onurl={imageUrlSet} onclose={closeImageChooser} />
{/if}