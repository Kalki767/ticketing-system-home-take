import { useEffect, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Spinner } from "../../components/ui";
import { fetchQr } from "./api";

export function QrImage({ ticketId, filename }: { ticketId: string; filename: string }) {
  const query = useQuery({ queryKey: ["qr", ticketId], queryFn: () => fetchQr(ticketId), staleTime: Infinity });
  const [url, setUrl] = useState<string | null>(null);

  useEffect(() => {
    if (!query.data) return;
    const objectUrl = URL.createObjectURL(query.data);
    setUrl(objectUrl);
    return () => URL.revokeObjectURL(objectUrl);
  }, [query.data]);

  if (query.isError) return <p className="text-sm text-red-600">QR code unavailable</p>;
  if (!url) {
    return (
      <div className="flex h-40 items-center justify-center text-indigo-600">
        <Spinner />
      </div>
    );
  }
  return (
    <div className="text-center">
      <img src={url} alt={`QR code for ${filename}`} className="mx-auto h-40 w-40" />
      <a href={url} download={`${filename}.png`} className="mt-1 inline-block text-sm font-medium text-indigo-600">
        Download QR
      </a>
    </div>
  );
}
