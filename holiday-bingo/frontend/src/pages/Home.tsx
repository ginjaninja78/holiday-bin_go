import { Button } from "@/components/ui/button";
import { Snowflake } from "lucide-react";

interface HomeProps {
  onNavigate: () => void;
}

export default function Home({ onNavigate }: HomeProps) {
  return (
    <div className="min-h-screen flex items-center justify-center p-4" style={{ background: "linear-gradient(to bottom, #f8fafc, #e2e8f0)" }}>
      <div className="max-w-4xl w-full">
        {/* Hero Section */}
        <div className="text-center mb-12">
          <div className="flex items-center justify-center gap-3 mb-6">
            <Snowflake className="w-12 h-12 text-blue-600" style={{ animation: "spin 10s linear infinite" }} />
            <h1 className="text-6xl font-bold" style={{
              background: "linear-gradient(to right, #2563eb, #dc2626, #2563eb)",
              WebkitBackgroundClip: "text",
              WebkitTextFillColor: "transparent",
              backgroundClip: "text"
            }}>
              Holiday Bingo
            </h1>
            <Snowflake className="w-12 h-12 text-red-600" style={{ animation: "spin 10s linear infinite" }} />
          </div>
          <p className="text-xl text-gray-600 max-w-2xl mx-auto">
            A festive, corporate-friendly bingo game perfect for holiday parties and team events
          </p>
        </div>

        {/* Main Actions */}
        <div className="flex justify-center mb-12">
          {/* Host Game Card - Centered */}
          <div className="bg-white/60 backdrop-blur-sm rounded-3xl p-8 shadow-xl hover:shadow-2xl transition-shadow max-w-md w-full border border-gray-200">
            <div className="text-center mb-6">
              <div className="w-16 h-16 bg-blue-50 rounded-2xl flex items-center justify-center mx-auto mb-4">
                <span className="text-3xl">🎮</span>
              </div>
              <h2 className="text-2xl font-bold mb-2">Host a Game</h2>
              <p className="text-gray-600">
                Create a session and manage the game as host
              </p>
            </div>
            <Button
              onClick={onNavigate}
              size="lg"
              className="w-full text-lg py-6 bg-blue-600 hover:bg-blue-700"
            >
              Go to Host Dashboard
            </Button>
          </div>
        </div>

        {/* Features */}
        <div className="bg-white/60 backdrop-blur-sm rounded-2xl p-8 border border-gray-200">
          <h3 className="text-xl font-semibold mb-4 text-center">Features</h3>
          <div className="grid md:grid-cols-3 gap-6 text-center">
            <div>
              <div className="text-3xl mb-2">❄️</div>
              <h4 className="font-semibold mb-1">Winter Themed</h4>
              <p className="text-sm text-gray-600">
                Beautiful, corporate-safe holiday imagery
              </p>
            </div>
            <div>
              <div className="text-3xl mb-2">⚡</div>
              <h4 className="font-semibold mb-1">Real-time Play</h4>
              <p className="text-sm text-gray-600">
                Instant updates for all players
              </p>
            </div>
            <div>
              <div className="text-3xl mb-2">🔒</div>
              <h4 className="font-semibold mb-1">Secure & Fair</h4>
              <p className="text-sm text-gray-600">
                Built-in anti-cheat validation
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
