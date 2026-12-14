import { useEffect, useState } from "react";

/** La hora actual (ms), al día cada `everyMs`: para textos como «hace 3 minutos» o «se renueva a las 18:29». */
export function useNow(everyMs = 60_000): number {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const id = setInterval(() => setNow(Date.now()), everyMs);
    return () => clearInterval(id);
  }, [everyMs]);
  return now;
}
