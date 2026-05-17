export const SPORTS = [
  { id: "nfl", label: "NFL", blurbName: "the NFL" },
  { id: "ncaa-football", label: "NCAA Football" },
  { id: "nba", label: "NBA", blurbName: "the NBA" },
  // { id: "wnba", label: "WNBA", blurbName: "the WNBA" },
  // { id: "ncaa-basketball", label: "NCAA Basketball" },
  { id: "mlb", label: "MLB", blurbName: "the MLB" },
  // { id: "ncaa-baseball", label: "NCAA Baseball" },
  // { id: "soccer", label: "Soccer" },
  { id: "boxing", label: "Boxing" },
  // { id: "tennis", label: "Tennis" },
  // { id: "nhl", label: "NHL", blurbName: "the NHL" },
  { id: "nascar", label: "NASCAR" },
];

export const SPORT_LABELS = SPORTS.reduce(
  (labels, { id, label }) => ({
    ...labels,
    [id]: label,
  }),
  {},
);

export const SPORT_BLURB_NAMES = SPORTS.reduce(
  (names, { id, blurbName, label }) => ({
    ...names,
    [id]: blurbName || label,
  }),
  {},
);
