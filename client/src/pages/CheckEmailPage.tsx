import { useLocation, useNavigate } from "react-router-dom";

const CheckEmailPage = () => {
  const location = useLocation();
  const navigate = useNavigate();
  const state = location.state as
    | { email?: string; channel?: string; phone?: string }
    | null;
  const channel = state?.channel ?? "email";
  const email = state?.email;
  const phone = state?.phone;
  const heading = channel === "sms" ? "Check your messages" : "Check your inbox";
  const destination =
    channel === "sms"
      ? phone ?? "your phone number"
      : email ?? "your email address";
  const description =
    channel === "sms"
      ? "We’ve sent a secure SMS with your login link."
      : "We’ve sent a secure link to your inbox.";

  return (
    <div className="layout">
      <div className="card">
        <div className="badge">Magic link sent</div>
        <h1>{heading}</h1>
        <p>{description}</p>
        <p>
          Destination: <strong>{destination}</strong>
        </p>
        <p>The link expires in 10 minutes and can only be used once.</p>
        <button onClick={() => navigate("/")}>Back to login</button>
      </div>
    </div>
  );
};

export default CheckEmailPage;
