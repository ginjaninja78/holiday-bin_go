import { useState } from "react";
import Home from "./pages/Home";
import PlayScreen from "./pages/PlayScreen";
import { Toaster } from "sonner";

function App() {
  const [currentView, setCurrentView] = useState<"home" | "play">("home");

  return (
    <div className="min-h-screen bg-background text-foreground">
      <Toaster />
      {currentView === "home" && <Home onNavigate={() => setCurrentView("play")} />}
      {currentView === "play" && <PlayScreen onNavigate={() => setCurrentView("home")} />}
    </div>
  );
}

export default App;
