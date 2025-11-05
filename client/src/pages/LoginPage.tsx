import { FormEvent, useState } from "react";
import { useNavigate } from "react-router-dom";
import { sendMagicLink } from "../api/auth";

const LoginPage = () => {
  const navigate = useNavigate();
  const [email, setEmail] = useState("");
  const [phone, setPhone] = useState("");
  const [channel, setChannel] = useState<"email" | "sms">("email");
  const [status, setStatus] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (evt: FormEvent) => {
    evt.preventDefault();
    setLoading(true);
    setError(null);
    try {
      const trimmedEmail = email.trim();
      const trimmedPhone = phone.trim();
      if (channel === "sms" && trimmedPhone === "") {
        setError("Enter a phone number to receive the SMS magic link.");
        setLoading(false);
        return;
      }
      await sendMagicLink(trimmedEmail, channel, trimmedPhone || undefined);
      setStatus(
        channel === "sms"
          ? "Link sent via SMS! Check your device."
          : "Link sent! Check your inbox."
      );
      navigate("/check-email", {
        state: { email: trimmedEmail, channel, phone: trimmedPhone }
      });
    } catch (err) {
      setError("Unable to send magic link. Please try again.");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="layout">
      <div className="card">
        <div className="badge">HR REC AI</div>
        <h1>Passwordless login</h1>
        <p>Use your email or phone to receive a secure magic link.</p>

        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <label>Email</label>
            <input
              type="email"
              placeholder="you@company.com"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
            />
          </div>

          {channel === "sms" && (
            <div className="form-group">
              <label>Phone</label>
              <input
                type="tel"
                placeholder="+1 555 010 2020"
                value={phone}
                onChange={(e) => setPhone(e.target.value)}
                required={channel === "sms"}
              />
            </div>
          )}

          <div className="form-group">
            <label>Delivery</label>
            <div className="methods">
              <button
                type="button"
                className={channel === "email" ? "active" : ""}
                onClick={() => setChannel("email")}
              >
                Email
              </button>
              <button
                type="button"
                className={channel === "sms" ? "active" : ""}
                onClick={() => setChannel("sms")}
              >
                SMS
              </button>
            </div>
          </div>

          <button disabled={loading} type="submit">
            {loading ? "Sending..." : "Send magic link"}
          </button>
        </form>

        <p style={{ marginTop: 28, marginBottom: 12, fontWeight: 600 }}>
          Or continue with
        </p>
        <div className="methods">
          {["Google", "LinkedIn", "Apple", "GitHub"].map((provider) => (
            <button key={provider} type="button" onClick={() => setStatus(`${provider} SSO coming soon.`)}>
              {provider}
            </button>
          ))}
        </div>

        {status && <p>{status}</p>}
        {error && <p style={{ color: "#dc2626" }}>{error}</p>}
      </div>
    </div>
  );
};

export default LoginPage;
