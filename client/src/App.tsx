import { Route, Routes } from "react-router-dom";
import LoginPage from "./pages/LoginPage";
import CheckEmailPage from "./pages/CheckEmailPage";
import CallbackPage from "./pages/CallbackPage";
import MFASetupPage from "./pages/MFASetupPage";
import MFAVerifyPage from "./pages/MFAVerifyPage";
import AdminAuditPage from "./pages/AdminAuditPage";

const App = () => {
  return (
    <Routes>
      <Route path="/" element={<LoginPage />} />
      <Route path="/check-email" element={<CheckEmailPage />} />
      <Route path="/callback" element={<CallbackPage />} />
      <Route path="/mfa-setup" element={<MFASetupPage />} />
      <Route path="/mfa-verify" element={<MFAVerifyPage />} />
      <Route path="/admin/audit" element={<AdminAuditPage />} />
    </Routes>
  );
};

export default App;
