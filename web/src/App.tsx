import { BrowserRouter, Route, Routes } from "react-router";

import { AdminLayout } from "./pages/AdminLayout";
import { HomePage } from "./pages/HomePage";
import { ParticipantPage } from "./pages/ParticipantPage";
import { ScreenPage } from "./pages/ScreenPage";
import { EditSessionPage, NewSessionPage } from "./pages/SessionEditorPages";
import { SessionsPage } from "./pages/SessionsPage";

export function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<HomePage />} />
        <Route path="/admin" element={<AdminLayout />}>
          <Route index element={<SessionsPage />} />
          <Route path="new" element={<NewSessionPage />} />
          <Route path="sessions/:code" element={<EditSessionPage />} />
        </Route>
        <Route path="/:code" element={<ParticipantPage />} />
        <Route path="/:code/screen" element={<ScreenPage />} />
        <Route path="*" element={<HomePage />} />
      </Routes>
    </BrowserRouter>
  );
}
