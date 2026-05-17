import { useEffect, useState } from "react";
import api from "../api";
import { API_BASE_URL } from "../config";
import { clearStreamReconnecting, setStreamReconnecting } from "../utils/liveStreams";

const STREAM_KEY = "mybets";

export default function useMyBets(loggedIn, event, sport, dispatch, eventType) {
  const [bets, setBets] = useState([]);

  useEffect(() => {
    if (!loggedIn || !event?.id) {
      clearStreamReconnecting(STREAM_KEY);
      setBets((prev) => (prev.length === 0 ? prev : []));
      return;
    }

    const isLiveMode = eventType === "active";
    let isIntentionalClose = false;
    let hasSnapshot = false;

    setBets([]);

    const params = new URLSearchParams();
    params.set("eventID", String(event.id));
    if (sport) params.set("sport", sport);

    const source = new EventSource(
      `${API_BASE_URL}/mybets?${params.toString()}`,
      { withCredentials: true }
    );

    source.onopen = () => {
      clearStreamReconnecting(STREAM_KEY);
    };

    source.onmessage = (e) => {
      try {
        const data = JSON.parse(e.data);
        setBets(data.bets ?? []);
      } catch (err) {
        console.error(err);
        return;
      }

      if (!isLiveMode) {
        hasSnapshot = true;
        isIntentionalClose = true;
        clearStreamReconnecting(STREAM_KEY);
        source.close();
        return;
      }

      api
        .get("/session")
        .then((sessionRes) => {
          dispatch({
            type: "UPDATE_BALANCE",
            balance: sessionRes.data.balance,
          });
        })
        .catch((err) => console.error(err));
    };

    source.onerror = (err) => {
      if (!isLiveMode && (isIntentionalClose || hasSnapshot)) {
        return;
      }
      console.error(err);
      setStreamReconnecting(STREAM_KEY, true);
    };

    const handleServerShutdown = () => {
      if (!isLiveMode) {
        return;
      }
      setStreamReconnecting(STREAM_KEY, true);
    };
    source.addEventListener?.("server_shutdown", handleServerShutdown);

    return () => {
      isIntentionalClose = true;
      source.removeEventListener?.("server_shutdown", handleServerShutdown);
      clearStreamReconnecting(STREAM_KEY);
      source.close();
    };
  }, [loggedIn, event?.id, sport, dispatch, eventType]);

  useEffect(() => {
    if (!loggedIn) {
      clearStreamReconnecting(STREAM_KEY);
      setBets([]);
    }
  }, [loggedIn]);

  return bets;
}
