import { useEffect, useState } from "react";

const reconnectingStreams = new Map();
const listeners = new Set();

function emit() {
  for (const listener of listeners) {
    listener();
  }
}

export function setStreamReconnecting(streamKey, reconnecting) {
  if (!streamKey) return;
  if (reconnecting) {
    reconnectingStreams.set(streamKey, true);
  } else {
    reconnectingStreams.delete(streamKey);
  }
  emit();
}

export function clearStreamReconnecting(streamKey) {
  if (!streamKey) return;
  reconnectingStreams.delete(streamKey);
  emit();
}

export function useAnyStreamReconnecting() {
  const [isReconnecting, setIsReconnecting] = useState(reconnectingStreams.size > 0);

  useEffect(() => {
    const onChange = () => {
      setIsReconnecting(reconnectingStreams.size > 0);
    };
    listeners.add(onChange);
    return () => {
      listeners.delete(onChange);
    };
  }, []);

  return isReconnecting;
}

export function useStreamReconnecting(streamKey) {
  const [isReconnecting, setIsReconnecting] = useState(
    Boolean(streamKey && reconnectingStreams.has(streamKey))
  );

  useEffect(() => {
    const onChange = () => {
      setIsReconnecting(Boolean(streamKey && reconnectingStreams.has(streamKey)));
    };
    listeners.add(onChange);
    onChange();
    return () => {
      listeners.delete(onChange);
    };
  }, [streamKey]);

  return isReconnecting;
}
