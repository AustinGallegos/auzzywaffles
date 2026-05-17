import { useCallback } from "react";
import { useNavigate } from "react-router-dom";

const logoModules = import.meta.glob(
  "../assets/auzzywaffles-logo.{png,jpg,jpeg,svg}",
  {
    eager: true,
    import: "default",
  },
);

const [logoSrc] = Object.values(logoModules);

function Logo() {
  const navigate = useNavigate();

  const handleClick = useCallback(
    (event) => {
      event.preventDefault();
      navigate("/");
    },
    [navigate],
  );

  return (
    <a href="/" className="appLogo" aria-label="AuzzyWaffles home" onClick={handleClick}>
      {typeof logoSrc === "string" ? (
        <img src={logoSrc} alt="AuzzyWaffles logo" />
      ) : (
        <span className="appLogoText" aria-hidden="true">
          AuzzyWaffles
        </span>
      )}
    </a>
  );
}

export default Logo;
