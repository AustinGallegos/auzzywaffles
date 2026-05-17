import { useEffect } from "react";
import StreamStandings from "./components/StreamStandings.jsx";
import "./App.css";

export default function OverlayStandingsPage() {
  useEffect(() => {
    document.body.classList.add("overlayPageBody");
    return () => {
      document.body.classList.remove("overlayPageBody");
    };
  }, []);

  return (
    <div className="overlayPage" data-testid="overlay-standings-page">
      <StreamStandings
        variant="overlay"
        showGlassCard={false}
      />
    </div>
  );
}
