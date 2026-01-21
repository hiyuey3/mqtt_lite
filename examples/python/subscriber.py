"""
MQTT Lite - Python订阅者示例
使用paho-mqtt客户端库
"""

import paho.mqtt.client as mqtt
import json
import signal
import sys


def on_connect(client, userdata, flags, rc, properties=None):
    print(f"Connected with result code {rc}")
    client.subscribe("test/#", qos=1)
    print("Subscribed to test/#")


def on_message(client, userdata, msg):
    print(f"\n--- New Message ---")
    print(f"Topic: {msg.topic}")
    print(f"QoS: {msg.qos}")
    print(f"Payload: {msg.payload.decode()}")

    try:
        data = json.loads(msg.payload.decode())
        print(f"JSON Data: {json.dumps(data, indent=2, ensure_ascii=False)}")
    except json.JSONDecodeError:
        pass


def on_subscribe(client, userdata, mid, reason_codes, properties=None):
    print(f"Subscribed with mid: {mid}")
    print(f"Reason codes: {reason_codes}")


def on_disconnect(client, userdata, rc, properties=None):
    if rc != 0:
        print(f"Unexpected disconnection. Reconnecting...")
        client.reconnect()
    else:
        print("Disconnected")


def signal_handler(sig, frame):
    print("\nStopping...")
    client.disconnect()
    sys.exit(0)


def main():
    global client

    broker = "localhost"
    port = 1883
    client_id = "python_subscriber"
    username = "admin"
    password = "admin123"

    client = mqtt.Client(mqtt.CallbackAPIVersion.VERSION2, client_id)
    client.username_pw_set(username, password)

    client.on_connect = on_connect
    client.on_message = on_message
    client.on_subscribe = on_subscribe
    client.on_disconnect = on_disconnect

    signal.signal(signal.SIGINT, signal_handler)

    print(f"Connecting to {broker}:{port}...")
    client.connect(broker, port, 60)

    print("Listening for messages...")
    client.loop_forever()


if __name__ == "__main__":
    main()
