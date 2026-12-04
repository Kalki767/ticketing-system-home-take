import { useMutation } from "@tanstack/react-query";
import { api, errorMessage } from "../lib/api";
import { Alert, Button } from "./ui";

interface Props {
  path: string;
  filename: string;
  children: string;
}

export function DownloadButton({ path, filename, children }: Props) {
  const download = useMutation({
    mutationFn: async () => {
      const url = URL.createObjectURL(await api.blob(path));
      const link = document.createElement("a");
      link.href = url;
      link.download = filename;
      link.click();
      URL.revokeObjectURL(url);
    },
  });

  return (
    <div className="space-y-2">
      <Button variant="secondary" loading={download.isPending} onClick={() => download.mutate()}>
        {children}
      </Button>
      {download.isError && <Alert tone="error">{errorMessage(download.error)}</Alert>}
    </div>
  );
}
