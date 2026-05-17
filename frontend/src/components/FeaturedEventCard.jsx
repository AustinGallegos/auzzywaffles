import { formatDollars } from "../utils/money";
import { formatTime } from "../utils/time";

function getPoolAmount(featuredEvent, side) {
  if (!featuredEvent?.pools || !side) {
    return 0;
  }
  const pool = featuredEvent.pools.find((item) => item.side === side);
  return pool?.amount ?? 0;
}

export function getFeaturedEventMetrics(featuredEvent) {
  const sideAPool = getPoolAmount(featuredEvent, featuredEvent?.sideA);
  const sideBPool = getPoolAmount(featuredEvent, featuredEvent?.sideB);
  const totalPool = sideAPool + sideBPool;

  return {
    sideAPool,
    sideBPool,
    totalPool,
    sideAMultiplier: sideAPool > 0 ? totalPool / sideAPool : 1,
    sideBMultiplier: sideBPool > 0 ? totalPool / sideBPool : 1,
    featuredEventDescription: featuredEvent?.description?.trim() || "No description",
    endedAtLabel: featuredEvent
      ? new Date(featuredEvent.endTime).toLocaleString([], {
          dateStyle: "short",
          timeStyle: "short",
        })
      : "",
  };
}

export default function FeaturedEventCard({
  featuredEvent,
  featuredEventType,
  featuredError,
  featuredTimeLeft,
  isFeaturedLoading,
  className = "",
  variant = "default",
  emptyBehavior = "message",
  footer = null,
}) {
  const classes = ["featuredEvent", className, `featuredEvent--${variant}`]
    .filter(Boolean)
    .join(" ");

  if (isFeaturedLoading) {
    return emptyBehavior === "hidden" ? null : (
      <section className={classes}>
        <p className="featuredEvent__empty">Loading featured event...</p>
      </section>
    );
  }

  if (featuredError) {
    return emptyBehavior === "hidden" ? null : (
      <section className={classes}>
        <p className="featuredEvent__error">{featuredError}</p>
      </section>
    );
  }

  if (!featuredEvent) {
    return emptyBehavior === "hidden" ? null : (
      <section className={classes}>
        <p className="featuredEvent__empty">No active or previous events yet.</p>
      </section>
    );
  }

  const {
    endedAtLabel,
    featuredEventDescription,
    sideAMultiplier,
    sideAPool,
    sideBMultiplier,
    sideBPool,
    totalPool,
  } = getFeaturedEventMetrics(featuredEvent);

  return (
    <section className={classes}>
      <div className="featuredEvent__header">
        <div>
          <p className="featuredEvent__eyebrow">
            {featuredEventType === "active" ? "Active Event" : "Previous Event"}
          </p>
          <h2 className="featuredEvent__title">{featuredEvent.event}</h2>
        </div>
        <div className="featuredEvent__chips">
          <span className="featuredEvent__chip">{featuredEventDescription}</span>
        </div>
      </div>

      <div className="featuredEvent__meta">
        {featuredEventType === "active" ? (
          <p>
            Ends in: <strong>{formatTime(Math.max(featuredTimeLeft ?? 0, 0))}</strong>
          </p>
        ) : (
          <p>
            Ended: <strong>{endedAtLabel}</strong>
          </p>
        )}
        {featuredEventType === "previous" && (
          <p>
            Winner: <strong>{featuredEvent.winner || "TBD"}</strong>
          </p>
        )}
        <p>
          Total: <strong>{formatDollars(totalPool)}</strong>
        </p>
      </div>

      <div className="featuredEvent__sides">
        {featuredEvent.sideA && (
          <article className="featuredEvent__side">
            <div className="featuredEvent__sideHeader">
              <span
                className="featuredEvent__swatch"
                style={{ backgroundColor: featuredEvent.sideAColor || "#4fb3f6" }}
                aria-hidden="true"
              />
              <h3>{featuredEvent.sideA}</h3>
            </div>
            <p>Amount: {formatDollars(sideAPool)}</p>
            <p className="featuredEvent__sideMeta">
              Multiplier: x{sideAMultiplier.toFixed(2)}
            </p>
            {featuredEventType === "previous" && featuredEvent.winner === featuredEvent.sideA && (
              <p className="featuredEvent__winner">Winner</p>
            )}
          </article>
        )}

        {featuredEvent.sideB && (
          <article className="featuredEvent__side">
            <div className="featuredEvent__sideHeader">
              <span
                className="featuredEvent__swatch"
                style={{ backgroundColor: featuredEvent.sideBColor || "#3b82f6" }}
                aria-hidden="true"
              />
              <h3>{featuredEvent.sideB}</h3>
            </div>
            <p>Amount: {formatDollars(sideBPool)}</p>
            <p className="featuredEvent__sideMeta">
              Multiplier: x{sideBMultiplier.toFixed(2)}
            </p>
            {featuredEventType === "previous" && featuredEvent.winner === featuredEvent.sideB && (
              <p className="featuredEvent__winner">Winning Side</p>
            )}
          </article>
        )}
      </div>

      {footer}
    </section>
  );
}
