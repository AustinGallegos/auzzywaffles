import { useEffect } from "react";
import FeaturedEventCard from "./components/FeaturedEventCard.jsx";
import useFeaturedEventStream from "./hooks/useFeaturedEventStream";
import "./App.css";

export default function OverlayPage() {
  const {
    featuredEvent,
    featuredEventType,
    featuredError,
    featuredTimeLeft,
    isFeaturedLoading,
  } = useFeaturedEventStream();

  useEffect(() => {
    document.body.classList.add("overlayPageBody");
    return () => {
      document.body.classList.remove("overlayPageBody");
    };
  }, []);

  return (
    <div className="overlayPage" data-testid="overlay-page">
      <FeaturedEventCard
        className="overlayPage__card"
        variant="overlay"
        featuredEvent={featuredEvent}
        featuredEventType={featuredEventType}
        featuredError={featuredError}
        featuredTimeLeft={featuredTimeLeft}
        isFeaturedLoading={isFeaturedLoading}
        emptyBehavior="hidden"
      />
    </div>
  );
}
