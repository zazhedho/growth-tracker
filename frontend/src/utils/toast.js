export function toastReducer(toast, event) {
  switch (event.type) {
    case "show":
      return { id: (toast?.id ?? 0) + 1, text: event.text, deadline: event.now + 5000, remaining: null };
    case "dismiss":
      return null;
    case "expire":
      return toast === event.toast ? null : toast;
    case "pause":
      if (toast?.deadline == null) return toast;
      return { ...toast, deadline: null, remaining: Math.max(0, toast.deadline - event.now) };
    case "resume":
      if (toast?.remaining == null) return toast;
      return { ...toast, deadline: event.now + toast.remaining, remaining: null };
    default:
      return toast;
  }
}
