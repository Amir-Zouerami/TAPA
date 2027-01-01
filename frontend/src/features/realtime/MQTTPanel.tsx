import { Play, Send, Radio, Square } from 'lucide-react';

import { Input } from '@/shared/ui/Input';
import { FieldLabel } from '@/shared/ui/Field';
import { Checkbox } from '@/shared/ui/Checkbox';
import { ActionButton } from '@/shared/ui/Button';
import { CustomSelect } from '@/shared/ui/CustomSelect';
import { sectionCardClassName } from '@/shared/ui/SectionCard';

import { createPanelStore } from './panelStore';
import { StreamEventLog } from './StreamEventLog';
import { useStreamSession } from './useStreamSession';
import { InsecureTlsToggle } from './InsecureTlsToggle';

const useMqttDraft = createPanelStore({
  brokerUrl: 'mqtt://localhost:1883',
  insecureTls: false,
  clientId: 'tapa-mqtt-client',
  username: '',
  password: '',
  subTopic: 'tapa/test/#',
  subQos: 0,
  pubTopic: 'tapa/test/hello',
  pubQos: 0,
  pubRetain: false,
  pubPayload: '{"hello":"mqtt5"}',
});

const QOS_LEVELS = [0, 1, 2] as const;

function QosSelect({
  value,
  label,
  onChange,
}: {
  value: number;
  label: string;
  onChange: (qos: number) => void;
}) {
  return (
    <CustomSelect
      ariaLabel={label}
      value={String(value)}
      options={QOS_LEVELS.map((q) => ({
        value: String(q),
        label: `QoS ${String(q)}`,
      }))}
      onChange={(next) => {
        onChange(Number.parseInt(next, 10));
      }}
      className="w-[96px] shrink-0"
      menuMinWidth="110px"
    />
  );
}

/**
 * MQTT 5.0 broker client panel supporting connect/disconnect, topic
 * subscription with QoS, publishing with retain flag, and live message logs.
 */
export function MQTTPanel() {
  const { draft, patch } = useMqttDraft();
  const { session, connected, connecting, connect, disconnect, act } =
    useStreamSession('mqtt', 'MQTT');

  const subTopic = draft.subTopic.trim();
  const pubTopic = draft.pubTopic.trim();

  return (
    <div className="flex flex-1 flex-col gap-3 overflow-hidden p-4">
      <div className={`grid grid-cols-1 gap-2 p-3 sm:grid-cols-5 ${sectionCardClassName()}`}>
        <Input
          variant="compact"
          type="text"
          value={draft.brokerUrl}
          onChange={(e) => {
            patch({ brokerUrl: e.target.value });
          }}
          placeholder="mqtt://localhost:1883"
          aria-label="MQTT broker URL"
          className="sm:col-span-2"
        />

        <Input
          variant="compact"
          type="text"
          value={draft.clientId}
          onChange={(e) => {
            patch({ clientId: e.target.value });
          }}
          placeholder="Client ID"
          aria-label="MQTT client ID"
        />

        <div className="flex items-center gap-1.5">
          <Input
            variant="compact"
            type="text"
            value={draft.username}
            onChange={(e) => {
              patch({ username: e.target.value });
            }}
            placeholder="User (opt)"
            aria-label="MQTT username"
            autoComplete="off"
            className="w-1/2"
          />

          <Input
            variant="compact"
            type="password"
            value={draft.password}
            onChange={(e) => {
              patch({ password: e.target.value });
            }}
            placeholder="Pass (opt)"
            aria-label="MQTT password"
            autoComplete="new-password"
            className="w-1/2"
          />
        </div>

        {connected ? (
          <ActionButton
            tone="danger"
            onClick={() => {
              void disconnect();
            }}
          >
            <Square className="h-3.5 w-3.5" />
            Disconnect
          </ActionButton>
        ) : (
          <ActionButton
            tone="primary"
            disabled={connecting}
            aria-busy={connecting}
            onClick={() => {
              void connect((t) =>
                t.connectMqtt(
                  draft.brokerUrl.trim(),
                  draft.clientId.trim(),
                  draft.username.trim(),
                  draft.password,
                  draft.insecureTls,
                ),
              );
            }}
          >
            <Play className="h-3.5 w-3.5" />
            {connecting ? 'Connecting...' : 'Connect MQTT 5'}
          </ActionButton>
        )}
      </div>

      <div className="grid grid-cols-1 gap-3 lg:grid-cols-2">
        <div className={`flex items-center gap-2 p-2.5 ${sectionCardClassName()}`}>
          <Input
            variant="compact"
            type="text"
            value={draft.subTopic}
            onChange={(e) => {
              patch({ subTopic: e.target.value });
            }}
            placeholder="Subscribe topic filter"
            aria-label="MQTT subscribe topic"
            className="flex-1"
          />

          <QosSelect
            value={draft.subQos}
            label="Subscribe QoS"
            onChange={(subQos) => {
              patch({ subQos });
            }}
          />

          <ActionButton
            tone="secondary"
            disabled={!connected || !subTopic}
            onClick={() => {
              void act(
                (t, id) => t.subscribeMqtt(id, subTopic, draft.subQos),
                'MQTT subscribe failed',
              );
            }}
          >
            <Radio className="h-3.5 w-3.5" />
            Subscribe
          </ActionButton>
        </div>

        <div className={`flex flex-wrap items-center gap-2 p-2.5 ${sectionCardClassName()}`}>
          <Input
            variant="compact"
            type="text"
            value={draft.pubTopic}
            onChange={(e) => {
              patch({ pubTopic: e.target.value });
            }}
            placeholder="Publish topic"
            aria-label="MQTT publish topic"
            className="min-w-[140px] flex-1"
          />

          <QosSelect
            value={draft.pubQos}
            label="Publish QoS"
            onChange={(pubQos) => {
              patch({ pubQos });
            }}
          />

          <FieldLabel variant="inlineTightXs">
            <Checkbox
              variant="native"
              checked={draft.pubRetain}
              onChange={(e) => {
                patch({ pubRetain: e.target.checked });
              }}
            />
            Retain
          </FieldLabel>

          <Input
            variant="compact"
            type="text"
            value={draft.pubPayload}
            onChange={(e) => {
              patch({ pubPayload: e.target.value });
            }}
            placeholder="Payload"
            aria-label="MQTT publish payload"
            className="min-w-[160px] flex-1"
          />

          <ActionButton
            tone="primary"
            disabled={!connected || !pubTopic}
            onClick={() => {
              void act(
                (t, id) =>
                  t.publishMqtt(
                    id,
                    pubTopic,
                    draft.pubPayload,
                    draft.pubQos,
                    draft.pubRetain,
                  ),
                'MQTT publish failed',
              );
            }}
          >
            <Send className="h-3.5 w-3.5" />
            Publish
          </ActionButton>
        </div>
      </div>

      <InsecureTlsToggle
        checked={draft.insecureTls}
        onChange={(insecureTls) => {
          patch({ insecureTls });
        }}
      />

      <StreamEventLog
        session={session}
        emptyLabel="Connect to an MQTT 5.0 broker to subscribe and publish messages."
        errorPrefix="MQTT error"
      />
    </div>
  );
}
