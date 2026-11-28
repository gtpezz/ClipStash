import { Events, WML } from "@wailsio/runtime";
import Header from "./components/Header";
import "./App.css"
import ClipCard from "./components/ClipCard";
import Footer from "./components/Footer";
import { ClipItem } from "../bindings/changeme/backend/models";
import { useState, useEffect, useCallback } from "react";
import {
	GetHistory,
	TogglePin,
	DeleteItem,
	ClearUnpinned
} from "../bindings/changeme/backend/services/storageservice";
import { IsPaused, TogglePause } from "../bindings/changeme/backend/services/clipboardservice";
import ClipCardList from "./components/ClipCardList";

function App() {

	const [items, setItems] = useState([])
	const [searchQuery, setSearchQuery] = useState("")
	const [isPaused, setIsPaused] = useState(false)

	const loadHistory = useCallback(async (query) => {
		try {
			const data = await GetHistory(query)

			setItems(data || [])
		} catch (error) {
			console.log(error)
		}
	},
		[],
	)

	useEffect(() => {
		loadHistory(searchQuery)
	}, [searchQuery, loadHistory])

	useEffect(() => {
		IsPaused().then(setIsPaused).catch(console.error)
	}, [])

	useEffect(() => {
		const unsubNewItem = Events.On("clipboard:new_item", () => {
			loadHistory(searchQuery)
		})

		const unsubPause = Events.On("clipboard:pause_changed", (event) => {
			setIsPaused(Boolean(event.data));
		})

		return () => {
			unsubNewItem();
			unsubPause();
		};
	}, [searchQuery, loadHistory])

	const handleSelect = (text) => {
		Events.Emit("ui:item_selected", text)
	}

	const handleTogglePin = async (id) => {
		await TogglePin(id);
		loadHistory(searchQuery);
	};

	const handleDelete = async (id) => {
		await DeleteItem(id);
		loadHistory(searchQuery);
	};

	const handleClearUnpinned = async () => {
		await ClearUnpinned();
		loadHistory(searchQuery);
	};

	const handleTogglePause = async () => {
		const newState = await TogglePause();
		setIsPaused(newState);
	};

	return (
		<div className="app-shell">
			<Header
				searchQuery={searchQuery}
				onSearchChange={setSearchQuery}
				isPaused={isPaused}
				onTogglePause={handleTogglePause}
			/>

			{isPaused && (
				<div className="pause-banner">
					<span className="pulse-dot" />
					Режим инкогнито: буфер не записывается
				</div>
			)}

			<main className="content-area">
				<ClipCardList
					items={items}
					searchQuery={searchQuery}
					onSelect={handleSelect}
					onTogglePin={handleTogglePin}
					onDelete={handleDelete}
				/>
			</main>

			<Footer
				itemsCount={items.length}
				maxItems={50}
				onClearUnpinned={handleClearUnpinned}
			/>
		</div>
	);
}

export default App
