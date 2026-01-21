"""
MQTT Lite - Python发布者示例
使用paho-mqtt客户端库
"""

import paho.mqtt.client as mqtt
import time
import json


def on_connect(client, userdata, flags, rc):
    print(f"Connected with result code {rc}")


def on_publish(client, userdata, mid):
    print(f"Message {mid} published")


def on_disconnect(client, userdata, rc):
    if rc != 0:
        print(f"Unexpected disconnection. Reconnecting...")
        client.reconnect()


def main():
    broker = "localhost"
    port = 1883
    client_id = "python_publisher"
    username = "admin"
    password = "admin123"

    client = mqtt.Client(mqtt.CallbackAPIVersion.VERSION2, client_id)
    client.username_pw_set(username, password)

    client.on_connect = on_connect
    client.on_publish = on_publish
    client.on_disconnect = on_disconnect

    print(f"Connecting to {broker}:{port}...")
    client.connect(broker, port, 60)

    client.loop_start()

    time.sleep(1)

    for i in range(10):
        message = {"id": i, "timestamp": time.time(), "data": f"Message {i}"}

        payload = json.dumps(message)
        topic = f"test/message/{i}"
        qos = 1

        result = client.publish(topic, payload, qos=qos)
        if result.rc == mqtt.MQTT_ERR_SUCCESS:
            print(f"Published to {topic}: {payload}")
        else:
            print(f"Failed to publish to {topic}")

        time.sleep(1)

    client.loop_stop()
    client.disconnect()
    print("Disconnected")


if __name__ == "__main__":
    main()
