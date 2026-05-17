import { useEffect, useState } from "react";
import { API_BASE_URL } from "../config";
import {
  clearStreamReconnecting,
  setStreamReconnecting,
} from "../utils/liveStreams";

export const FEATURED_STREAM_KEY = "featured-event";

export default function useFeaturedEventStream() {
  const [featuredEvent, setFeaturedEvent] = useState(null);
  const [featuredEventType, setFeaturedEventType] = useState(null);
  const [isTwitchLive, setIsTwitchLive] = useState(false);
  const [isFeaturedLoading, setIsFeaturedLoading] = useState(true);
  const [featuredError, setFeaturedError] = useState(null);
  const [featuredTimeLeft, setFeaturedTimeLeft] = useState(null);
  const [songSearchEnabled, setSongSearchEnabled] = useState(false);

  useEffect(() => {
    setIsFeaturedLoading(true);
    setFeaturedError(null);

    const source = new EventSource(`${API_BASE_URL}/featured-event`, {
      withCredentials: true,
    });

    source.onopen = () => {
      clearStreamReconnecting(FEATURED_STREAM_KEY);
      setFeaturedError(null);
    };

    source.onmessage = (e) => {
      try {
        const payload = JSON.parse(e.data);
        setFeaturedEvent(payload?.event ?? null);
        setFeaturedEventType(payload?.eventType ?? null);
        setIsTwitchLive(payload?.isLive === true);
        setSongSearchEnabled(payload?.songSearchEnabled === true);
        setFeaturedError(null);
        setIsFeaturedLoading(false);
      } catch (err) {
        console.error(err);
        setFeaturedError("Could not load events right now.");
        setFeaturedEvent(null);
        setFeaturedEventType(null);
        setIsTwitchLive(false);
        setSongSearchEnabled(false);
        setIsFeaturedLoading(false);
      }
    };

    source.onerror = (err) => {
      console.error(err);
      setStreamReconnecting(FEATURED_STREAM_KEY, true);
      setFeaturedError("Reconnecting to live updates...");
      setIsFeaturedLoading(false);
    };

    const handleServerShutdown = () => {
      setStreamReconnecting(FEATURED_STREAM_KEY, true);
      setFeaturedError("Reconnecting to live updates...");
      setIsFeaturedLoading(false);
    };
    source.addEventListener?.("server_shutdown", handleServerShutdown);

    return () => {
      source.removeEventListener?.("server_shutdown", handleServerShutdown);
      clearStreamReconnecting(FEATURED_STREAM_KEY);
      source.close();
    };
  }, []);

  useEffect(() => {
    if (!featuredEvent || featuredEventType !== "active") {
      setFeaturedTimeLeft(null);
      return undefined;
    }

    const tick = () => {
      setFeaturedTimeLeft(Math.max(featuredEvent.endTime - Date.now(), 0));
    };

    tick();
    const interval = setInterval(tick, 1000);
    return () => clearInterval(interval);
  }, [featuredEvent, featuredEventType]);

  return {
    featuredEvent,
    featuredEventType,
    featuredError,
    featuredTimeLeft,
    isFeaturedLoading,
    isTwitchLive,
    songSearchEnabled,
  };
}
