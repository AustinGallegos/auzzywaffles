import { useEffect, useState } from "react";
import { API_BASE_URL } from "../config";
import { clearStreamReconnecting, setStreamReconnecting } from "../utils/liveStreams";

const STREAM_KEY = "notifications";

export default function useNotifications(loggedIn) {
  const [items, setItems] = useState([]);
  const [hasUnread, setHasUnread] = useState(false);
  const [error, setError] = useState(null);

  useEffect(() => {
    if (!loggedIn) {
      clearStreamReconnecting(STREAM_KEY);
      setItems([]);
      setHasUnread(false);
      setError(null);
      return;
    }

    const source = new EventSource(`${API_BASE_URL}/notifications`, {
      withCredentials: true,
    });

    source.onopen = () => {
      clearStreamReconnecting(STREAM_KEY);
      setError(null);
    };

    source.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        const notifications = Array.isArray(data.notifications)
          ? data.notifications
          : [];
        setItems(notifications);
        setHasUnread(notifications.some((notification) => notification && !notification.seen));
        setError(null);
      } catch (err) {
        console.error(err);
        setError(err);
      }
    };

    source.onerror = (err) => {
      console.error(err);
      setStreamReconnecting(STREAM_KEY, true);
      setError(err instanceof Error ? err : new Error("EventSource failed"));
    };

    const handleServerShutdown = () => {
      setStreamReconnecting(STREAM_KEY, true);
      setError(new Error("Server is restarting"));
    };
    source.addEventListener?.("server_shutdown", handleServerShutdown);

    return () => {
      source.removeEventListener?.("server_shutdown", handleServerShutdown);
      clearStreamReconnecting(STREAM_KEY);
      source.close();
    };
  }, [loggedIn]);

  useEffect(() => {
    if (!loggedIn) {
      clearStreamReconnecting(STREAM_KEY);
      setItems([]);
      setHasUnread(false);
      setError(null);
    }
  }, [loggedIn]);

  return { items, hasUnread, error };
}
