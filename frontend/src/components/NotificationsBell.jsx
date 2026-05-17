import { useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import api from "../api";
import useNotifications from "../hooks/useNotifications";

export default function NotificationsBell({ loggedIn }) {
  const { items, hasUnread, error } = useNotifications(loggedIn);
  const [open, setOpen] = useState(false);
  const buttonRef = useRef(null);
  const dropdownRef = useRef(null);
  const EDGE_PADDING = 16;

  const notifications = useMemo(() => {
    return [...items].sort((a, b) => {
      const aTime = a?.created_at ? new Date(a.created_at).getTime() : 0;
      const bTime = b?.created_at ? new Date(b.created_at).getTime() : 0;
      return bTime - aTime;
    });
  }, [items]);

  useEffect(() => {
    if (!open) return;

    const handlePointer = (event) => {
      const target = event.target;
      if (
        dropdownRef.current &&
        !dropdownRef.current.contains(target) &&
        buttonRef.current &&
        !buttonRef.current.contains(target)
      ) {
        setOpen(false);
      }
    };

    const handleKeyDown = (event) => {
      if (event.key === "Escape") {
        setOpen(false);
      }
    };

    document.addEventListener("mousedown", handlePointer);
    document.addEventListener("touchstart", handlePointer);
    document.addEventListener("keydown", handleKeyDown);

    return () => {
      document.removeEventListener("mousedown", handlePointer);
      document.removeEventListener("touchstart", handlePointer);
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [open]);

  useEffect(() => {
    if (!loggedIn) {
      setOpen(false);
    }
  }, [loggedIn]);

  useLayoutEffect(() => {
    if (!open) {
      if (dropdownRef.current) {
        dropdownRef.current.style.removeProperty("--dropdown-shift");
      }
      return;
    }

    if (typeof window === "undefined") {
      return undefined;
    }

    const dropdownEl = dropdownRef.current;
    if (!dropdownEl) {
      return undefined;
    }

    const updatePosition = () => {
      const element = dropdownRef.current;
      if (!element) {
        return;
      }

      element.style.setProperty("--dropdown-shift", "0px");

      const rect = element.getBoundingClientRect();
      const viewportWidth = window.innerWidth;

      let shift = 0;

      if (rect.left < EDGE_PADDING) {
        shift += EDGE_PADDING - rect.left;
      }

      if (rect.right > viewportWidth - EDGE_PADDING) {
        shift -= rect.right - (viewportWidth - EDGE_PADDING);
      }

      const finalShift = Math.abs(shift) < 0.5 ? 0 : Math.round(shift);

      if (finalShift === 0) {
        element.style.removeProperty("--dropdown-shift");
      } else {
        element.style.setProperty("--dropdown-shift", `${finalShift}px`);
      }
    };

    const rafId = window.requestAnimationFrame(updatePosition);

    window.addEventListener("resize", updatePosition);
    window.addEventListener("orientationchange", updatePosition);

    return () => {
      window.cancelAnimationFrame(rafId);
      window.removeEventListener("resize", updatePosition);
      window.removeEventListener("orientationchange", updatePosition);
      if (dropdownRef.current) {
        dropdownRef.current.style.removeProperty("--dropdown-shift");
      }
    };
  }, [open, notifications.length]);

  const handleToggle = () => {
    if (!loggedIn) return;
    setOpen((prev) => !prev);
  };

  const handleDismiss = async (event, notification) => {
    event.stopPropagation();
    event.preventDefault();
    try {
      const betIds = Array.isArray(notification?.bet_ids)
        ? notification.bet_ids
        : [];
      if (betIds.length === 0) {
        return;
      }
      await api.post(`/notifications/${notification.event_id}/dismiss`, {
        bet_ids: betIds,
      });
    } catch (err) {
      console.error(err);
    }
  };

  return (
    <div className="notificationsBell">
      <button
        type="button"
        className="notificationsBell__button"
        aria-haspopup="true"
        aria-expanded={open}
        aria-label="Notifications"
        onClick={handleToggle}
        ref={buttonRef}
      >
        <svg
          className="notificationsBell__icon"
          viewBox="0 0 24 24"
          role="img"
          aria-hidden="true"
        >
          <path
            fill="currentColor"
            d="M12 2a6 6 0 0 0-6 6v3.586l-.707.707A1 1 0 0 0 6 14h12a1 1 0 0 0 .707-1.707L18 11.586V8a6 6 0 0 0-6-6Zm0 20a3 3 0 0 0 2.995-2.824L15 19h-6a3 3 0 0 0 2.824 2.995L12 22Z"
          />
        </svg>
        {hasUnread && <span className="notificationsBell__badge" aria-hidden="true" />}
      </button>

      {open && (
        <div className="notificationsDropdown" ref={dropdownRef} role="dialog" aria-label="Notifications list">
          <div className="notificationsDropdown__header">
            <span>Notifications</span>
          </div>
          {error && (
            <div className="notificationsDropdown__error">Failed to load notifications.</div>
          )}
          {notifications.length === 0 && !error ? (
            <div className="notificationsDropdown__empty">No New Notifications</div>
          ) : (
            <ul className="notificationsDropdown__list">
              {notifications.map((notification) => {
                const amount = Math.abs(notification?.net_amount ?? 0);
                const formattedAmount = amount;
                const resultLabel = (() => {
                  switch (notification?.result) {
                    case "win":
                      return `Win · +🧇${formattedAmount}`;
                    case "loss":
                      return `Loss · -🧇${formattedAmount}`;
                    case "refund":
                      return `Draw · 🧇${formattedAmount}`;
                    default:
                      return formattedAmount ? `Update · 🧇${formattedAmount}` : "Update";
                  }
                })();
                const betIds = Array.isArray(notification?.bet_ids)
                  ? notification.bet_ids
                  : [];
                const betCount = betIds.length;
                const betsLabel =
                  betCount > 1 ? `${betCount} wagers` : betCount === 1 ? "1 wager" : "";
                const sideLabel = notification?.side || "";
                const detailsLabel =
                  betsLabel && sideLabel
                    ? `${betsLabel} · ${sideLabel}`
                    : betsLabel || sideLabel;
                const createdAt = notification?.created_at
                  ? new Date(notification.created_at)
                  : null;
                const dateLabel = createdAt
                  ? createdAt.toLocaleDateString(undefined, {
                      year: "numeric",
                      month: "short",
                      day: "numeric",
                    })
                  : "";
                const dateTimeValue = createdAt
                  ? createdAt.toISOString().split("T")[0]
                  : undefined;

                const betKey = betIds.join("-");
                return (
                  <li
                    key={`${notification.event_id}-${notification.side || ""}-${betKey}-${notification.updated_at || ""}`}
                  >
                    <div className="notificationsDropdown__item">
                      <div className="notificationsDropdown__main">
                        <span className="notificationsDropdown__title">
                          {notification?.event?.name ?? "Event"}
                        </span>
                        {detailsLabel && (
                          <span className="notificationsDropdown__details">
                            {detailsLabel}
                          </span>
                        )}
                        <span className="notificationsDropdown__result">{resultLabel}</span>
                        <time
                          className="notificationsDropdown__time"
                          dateTime={dateTimeValue}
                        >
                          {dateLabel}
                        </time>
                      </div>
                      <button
                        type="button"
                        className="notificationsDropdown__dismiss"
                        aria-label="Dismiss notification"
                        onClick={(evt) => handleDismiss(evt, notification)}
                      >
                        ×
                      </button>
                    </div>
                  </li>
                );
              })}
            </ul>
          )}
        </div>
      )}
    </div>
  );
}
