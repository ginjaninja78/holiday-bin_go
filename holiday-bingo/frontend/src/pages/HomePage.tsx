import { Button } from '../components/ui/button';
import { Gamepad2, Snowflake, Zap, Lock } from 'lucide-react';

/**
 * HomePage Component
 * 
 * Landing page matching the design mockup with:
 * - Festive title with snowflake decorations
 * - "Host a Game" call-to-action card
 * - Feature highlights section
 * 
 * Design Specs:
 * - Light gray/blue gradient background
 * - Centered layout with max-width
 * - Prominent blue CTA button
 * - Feature icons with descriptions
 * 
 * @component
 */
interface HomePageProps {
  onHostGame: () => void;
}

export function HomePage({ onHostGame }: HomePageProps) {
  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-100 to-blue-50 py-12 px-4">
      <div className="max-w-4xl mx-auto">
        {/* Header with Holiday Bingo title */}
        <div className="text-center mb-12">
          <h1 className="text-6xl font-bold mb-4 flex items-center justify-center gap-4">
            <Snowflake className="w-12 h-12 text-blue-600" />
            <span>
              <span className="text-blue-600">Holiday</span>{' '}
              <span className="text-red-600">Bingo</span>
            </span>
            <Snowflake className="w-12 h-12 text-red-600" />
          </h1>
          <p className="text-xl text-gray-600">
            A festive, corporate-friendly bingo game perfect for holiday parties and team events
          </p>
        </div>

        {/* Host a Game Card */}
        <div className="bg-white rounded-lg shadow-xl p-8 mb-16 text-center">
          <div className="inline-flex items-center justify-center w-16 h-16 bg-blue-100 rounded-lg mb-4">
            <Gamepad2 className="w-8 h-8 text-blue-600" />
          </div>
          <h2 className="text-2xl font-bold mb-2">Host a Game</h2>
          <p className="text-gray-600 mb-6">
            Create a session and manage the game as host
          </p>
          <Button
            onClick={onHostGame}
            size="lg"
            className="bg-blue-600 hover:bg-blue-700 text-white px-8 py-6 text-lg"
          >
            Go to Host Dashboard
          </Button>
        </div>

        {/* Features Section */}
        <div>
          <h2 className="text-3xl font-bold text-center mb-8">Features</h2>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-8">
            {/* Winter Themed */}
            <div className="text-center">
              <div className="inline-flex items-center justify-center w-16 h-16 bg-blue-100 rounded-full mb-4">
                <Snowflake className="w-8 h-8 text-blue-600" />
              </div>
              <h3 className="text-xl font-semibold mb-2">Winter Themed</h3>
              <p className="text-gray-600">
                Beautiful, corporate-safe holiday imagery
              </p>
            </div>

            {/* Real-time Play */}
            <div className="text-center">
              <div className="inline-flex items-center justify-center w-16 h-16 bg-yellow-100 rounded-full mb-4">
                <Zap className="w-8 h-8 text-yellow-600" />
              </div>
              <h3 className="text-xl font-semibold mb-2">Real-time Play</h3>
              <p className="text-gray-600">
                Instant updates for all players
              </p>
            </div>

            {/* Secure & Fair */}
            <div className="text-center">
              <div className="inline-flex items-center justify-center w-16 h-16 bg-green-100 rounded-full mb-4">
                <Lock className="w-8 h-8 text-green-600" />
              </div>
              <h3 className="text-xl font-semibold mb-2">Secure & Fair</h3>
              <p className="text-gray-600">
                Built-in anti-cheat validation
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
