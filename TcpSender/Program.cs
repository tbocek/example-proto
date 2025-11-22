using System.Net.Sockets;
using System.Text;

class TcpSenderExample
{
    static async Task Main()
    {
        Console.WriteLine("connecting...");

        using TcpClient client = new TcpClient();
        await client.ConnectAsync("127.0.0.1", 7000);

        byte[] buf = new byte[15];
        buf[0] = 5;
        Array.Copy(Encoding.UTF8.GetBytes("Anybody there?"), 0, buf, 1, 14);

        await client.GetStream().WriteAsync(buf, 0, buf.Length);

        Console.WriteLine("sent message!");
    }
}
