// El agente de Bluetooth: espera a que BlueZ tenga el agente registrado
// antes de mandar los pedidos, confirma lo que pide BlueZ y al vincular
// confía y conecta el dispositivo. Lo corre shell/preview/test.sh.
import QtQuick
import QtTest
import qs.common

Item {
    id: top
    width: 400
    height: 300

    TestCase {
        name: "Bluetooth"
        when: windowShown

        function init() {
            failOnWarning(/TypeError|ReferenceError/);
            BluetoothPair.registered = false;
            BluetoothPair.pending = [];
            BluetoothPair.pairing = "";
            BluetoothPair.message = "";
        }

        function test_waits_for_the_agent() {
            BluetoothPair.pair("AA:BB:CC:DD:EE:FF");
            compare(BluetoothPair.pending.length, 1, "todavía no hay agente");
            compare(BluetoothPair.pending[0], "pair AA:BB:CC:DD:EE:FF\n");
            BluetoothPair.handle("[bluetoothctl] # Agent registered");
            compare(BluetoothPair.pending.length, 1, "falta que sea el agente por defecto");
            BluetoothPair.handle("Default agent request successful");
            verify(BluetoothPair.registered);
            compare(BluetoothPair.pending.length, 0, "el pedido sale al registrarse");
        }

        function test_confirms_passkey() {
            BluetoothPair.handle("[agent] Confirm passkey 123456 (yes/no):");
            verify(BluetoothPair.message.includes("123456"), "se muestra el código");
        }

        function test_paired_trusts_and_connects() {
            BluetoothPair.pairing = "AA:BB:CC:DD:EE:FF";
            BluetoothPair.handle("[CHG] Device AA:BB:CC:DD:EE:FF Paired: yes");
            BluetoothPair.handle("Pairing successful");
            compare(BluetoothPair.pairing, "");
            compare(BluetoothPair.message, "");
        }

        function test_failed_pair_shows_message() {
            BluetoothPair.pairing = "AA:BB:CC:DD:EE:FF";
            BluetoothPair.handle("Failed to pair: org.bluez.Error.AuthenticationFailed");
            compare(BluetoothPair.pairing, "");
            verify(BluetoothPair.message !== "", "avisa que no se pudo");
        }

        function test_cancel() {
            BluetoothPair.cancel("AA:BB:CC:DD:EE:FF");
            compare(BluetoothPair.pending[0], "cancel-pairing AA:BB:CC:DD:EE:FF\n");
        }
    }
}
