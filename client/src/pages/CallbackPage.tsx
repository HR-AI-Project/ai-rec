import { useEffect, useState } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";
import { verifyMagicLink } from "../api/auth";
import { useAuthContext } from "../context/AuthContext";

const CallbackPage = () => {
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const { setPreAuth } = useAuthContext();
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const token = params.get("token");
    if (!token) {
      setError("Missing token");
      return;
    }
    const run = async () => {
      try {
        const res = await verifyMagicLink(token);
        setPreAuth({ token: res.preAuthToken, methods: res.methods });
        if (res.methods.length > 1) {
          navigate("/mfa-setup");
        } else {
          navigate("/mfa-verify");
        }
      } catch {
        setError("Verification failed");
      }
    };
    void run();
  }, [navigate, params, setPreAuth]);

  return (
    <div className="layout">
      <div className="card">
        <h1>Finishing login…</h1>
        <p>We are verifying your magic link and preparing MFA.</p>
        {error && <p style={{ color: "#dc2626" }}>{error}</p>}
      </div>
    </div>
  );
};

export default CallbackPage;
