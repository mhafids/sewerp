import { DatePicker } from '@/shared/components/ui/calendar/DatePicker';
import { TimePicker } from './TimePicker';

export interface DateTimePickerProps {
  date?: Date;
  time: string;
  onChange: (v: { date: Date; time: string }) => void;
}

export function DateTimePicker(props: DateTimePickerProps) {
  return (
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 min-w-0">
      <DatePicker
        label="Tanggal"
        value={props.date}
        onChange={(d) => props.onChange({ date: d, time: props.time })}
      />
      <TimePicker
        label="Waktu (WIB)"
        value={props.time}
        onChange={(t) => props.onChange({ date: props.date ?? new Date(), time: t })}
      />
    </div>
  );
}
