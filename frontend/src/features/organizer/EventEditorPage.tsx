import { useNavigate, useParams } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Alert, Badge, Button, Card, PageHeader, QueryView } from "../../components/ui";
import { errorMessage } from "../../lib/api";
import { getEvent } from "../events/api";
import { cancelEvent, createEvent, publishEvent, updateEvent } from "./api";
import { EventForm } from "./EventForm";
import { TicketTypeManager } from "./TicketTypeManager";

export function NewEventPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const create = useMutation({
    mutationFn: createEvent,
    onSuccess: (event) => {
      void queryClient.invalidateQueries({ queryKey: ["own-events"] });
      navigate(`/organizer/events/${event.id}`, { replace: true });
    },
  });

  return (
    <>
      <PageHeader title="New event" />
      <Card>
        <EventForm submitLabel="Create draft" pending={create.isPending} error={create.error} onSubmit={create.mutate} />
      </Card>
    </>
  );
}

export function EditEventPage() {
  const { id = "" } = useParams();
  const queryClient = useQueryClient();
  const event = useQuery({ queryKey: ["event", id], queryFn: () => getEvent(id) });

  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: ["event", id] });
    void queryClient.invalidateQueries({ queryKey: ["own-events"] });
  };
  const save = useMutation({ mutationFn: (input: Parameters<typeof updateEvent>[1]) => updateEvent(id, input), onSuccess: refresh });
  const publish = useMutation({ mutationFn: () => publishEvent(id), onSuccess: refresh });
  const cancel = useMutation({ mutationFn: () => cancelEvent(id), onSuccess: refresh });
  const actionError = publish.error ?? cancel.error;

  return (
    <QueryView query={event}>
      {(e) => (
        <div className="space-y-6">
          <PageHeader
            title={e.title}
            action={
              <div className="flex items-center gap-2">
                <Badge status={e.status} />
                {e.status === "draft" && (
                  <Button loading={publish.isPending} onClick={() => publish.mutate()}>
                    Publish
                  </Button>
                )}
                {e.status !== "cancelled" && (
                  <Button variant="danger" loading={cancel.isPending} onClick={() => cancel.mutate()}>
                    Cancel event
                  </Button>
                )}
              </div>
            }
          />
          {actionError && <Alert tone="error">{errorMessage(actionError)}</Alert>}
          {save.isSuccess && <Alert tone="success">Event saved.</Alert>}
          <Card>
            <EventForm
              key={e.id}
              initial={e}
              submitLabel="Save changes"
              pending={save.isPending}
              error={save.error}
              onSubmit={save.mutate}
            />
          </Card>
          <TicketTypeManager eventId={e.id} />
        </div>
      )}
    </QueryView>
  );
}
