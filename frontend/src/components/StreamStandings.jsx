import { useCallback, useEffect, useRef, useState } from "react";
import api from "../api";
import { useAuthState } from "../context/AuthContext";

const formatProfit = (profit) => {
  const abs = Math.abs(profit).toLocaleString("en-US");
  if (profit > 0) return `+🧇${abs}`;
  if (profit < 0) return `-🧇${abs}`;
  return `🧇${abs}`;
};

function StreamStandingsCard({
  error,
  isLoading,
  leaders,
  loadStandings,
  loggedIn,
  showGlassCard,
  subtitle,
  title,
  variant,
  yourProfit,
  yourRank,
}) {
  const cardClassName = [
    "streamStandingsCard",
    "featuredEvent",
    showGlassCard ? "glassCard" : null,
    variant === "overlay" ? "streamStandingsCard--overlay" : null,
  ]
    .filter(Boolean)
    .join(" ");

  const renderHeader = () => (
    <div className="featuredEvent__header">
      <div className="streamStandingsCard__heading">
        <h2 className="featuredEvent__title">{title}</h2>
        <p className="featuredEvent__eyebrow">{subtitle}</p>
      </div>
      <button
        type="button"
        className="leaderboardRefreshButton"
        aria-label="Refresh Stream Standings"
        onClick={loadStandings}
        disabled={isLoading}
      >
        <span
          className={`leaderboardRefreshButton__icon ${isLoading ? "leaderboardRefreshButton__icon--spinning" : ""}`}
          aria-hidden="true"
        >
          ↻
        </span>
      </button>
    </div>
  );

  const slots = new Array(9).fill(null);
  for (let i = 0; i < Math.min(9, leaders.length); i += 1) {
    slots[i] = leaders[i];
  }

  if (error) {
    return (
      <section className={cardClassName}>
        {renderHeader()}
        <p className="featuredEvent__error">{error}</p>
      </section>
    );
  }

  if (leaders.length === 0) {
    return (
      <section className={cardClassName}>
        {renderHeader()}
        <p className="featuredEvent__empty">No stream standings yet.</p>
      </section>
    );
  }

  return (
    <section className={cardClassName}>
      {renderHeader()}

      <div className="streamStandingsCard__grid">
        {slots.map((leader, idx) => {
          if (!leader) {
            return (
              <article
                key={`slot-${idx + 1}`}
                className="streamStandingsCard__tile streamStandingsCard__tile--empty"
                aria-hidden="true"
              />
            );
          }

          return (
            <article key={`${leader.username}-${idx}`} className="streamStandingsCard__tile">
              <p className="streamStandingsCard__rank">#{idx + 1}</p>
              <p className="streamStandingsCard__name">{leader.username}</p>
              <p className="streamStandingsCard__profit">{formatProfit(leader.profit)}</p>
            </article>
          );
        })}
      </div>

      {loggedIn && yourRank !== null && yourProfit !== null && (
        <div className="streamStandingsCard__meta">
          <span>Your Rank</span>
          <span>
            #{yourRank.toLocaleString("en-US")} · {formatProfit(yourProfit)}
          </span>
        </div>
      )}
    </section>
  );
}

export default function StreamStandings({ variant = "default", showGlassCard = true }) {
  const { loggedIn } = useAuthState();
  const [leaders, setLeaders] = useState([]);
  const [title, setTitle] = useState("Current Standings");
  const [subtitle, setSubtitle] = useState("For Active Stream");
  const [yourRank, setYourRank] = useState(null);
  const [yourProfit, setYourProfit] = useState(null);
  const [error, setError] = useState(null);
  const [isLoading, setIsLoading] = useState(false);
  const loadingRef = useRef(false);
  const requestIdRef = useRef(0);

  const loadStandings = useCallback(async () => {
    if (loadingRef.current) return;
    const requestId = requestIdRef.current + 1;
    requestIdRef.current = requestId;
    loadingRef.current = true;
    setIsLoading(true);
    try {
      const res = await api.get("/stream-standings");
      if (requestId !== requestIdRef.current) return;
      const data = res.data ?? {};
      setLeaders(data.leaders ?? []);
      setTitle(data.title ?? "Current Standings");
      setSubtitle(data.subtitle ?? "For Active Stream");
      if (typeof data.yourRank === "number" && typeof data.yourProfit === "number") {
        setYourRank(data.yourRank);
        setYourProfit(data.yourProfit);
      } else {
        setYourRank(null);
        setYourProfit(null);
      }
      setError(null);
    } catch (err) {
      if (requestId !== requestIdRef.current) return;
      console.error(err);
      setError("Unable to load stream standings.");
    } finally {
      if (requestId === requestIdRef.current) {
        loadingRef.current = false;
        setIsLoading(false);
      }
    }
  }, []);

  useEffect(() => {
    loadStandings();
    return () => {
      requestIdRef.current += 1;
      loadingRef.current = false;
    };
  }, [loadStandings]);

  useEffect(() => {
    if (!loggedIn) {
      setYourRank(null);
      setYourProfit(null);
    }
  }, [loggedIn]);

  return (
    <StreamStandingsCard
      error={error}
      isLoading={isLoading}
      leaders={leaders}
      loadStandings={loadStandings}
      loggedIn={loggedIn}
      showGlassCard={showGlassCard}
      subtitle={subtitle}
      title={title}
      variant={variant}
      yourProfit={yourProfit}
      yourRank={yourRank}
    />
  );
}
