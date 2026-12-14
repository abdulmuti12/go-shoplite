"""Exercise checkout through Go and Next.js against a disposable test database."""

import argparse
from concurrent.futures import ThreadPoolExecutor
from http.cookies import SimpleCookie
from http.client import HTTPConnection
import json
import secrets
import subprocess
from uuid import uuid4


def verify(args):
    def sql(statement):
        return subprocess.check_output([
            args.mysql, '--no-defaults', '--protocol=SOCKET', '--socket=' + args.socket,
            '-u', 'root', '-NB', 'shoplite_checkout_test', '-e', statement,
        ], text=True).strip()

    def request(port, method, path, body=None, *, token=None, cookie=None, fetch_site=None):
        conn = HTTPConnection('127.0.0.1', port, timeout=30)
        headers = {}
        if body is not None:
            headers['Content-Type'] = 'application/json'
        if token:
            headers['Authorization'] = 'Bearer ' + token
        if cookie:
            headers['Cookie'] = cookie
        if fetch_site:
            headers['Sec-Fetch-Site'] = fetch_site
        try:
            conn.request(method, path, json.dumps(body) if body is not None else None, headers)
            response = conn.getresponse()
            content = response.read()
            return response.status, json.loads(content), dict(response.getheaders())
        finally:
            conn.close()

    def go(method, path, body=None, token=None):
        return request(args.go_port, method, '/api/customers/' + path, body, token=token)

    def browser_checkout(body, cookie=None, fetch_site=None):
        return request(args.next_port, 'POST', '/api/checkout', body, cookie=cookie, fetch_site=fetch_site)

    def expect(label, response, status):
        assert response[0] == status, (label, response[0], response[1].get('message'))
        print(f'{label}: HTTP {status}', flush=True)
        return response[1].get('data')

    def customer():
        reference = secrets.token_hex(4)
        phone = '08' + str(int(reference, 16)).zfill(10)
        body = {'name': 'Customer Uji', 'email': f'checkout-{reference}@example.com', 'phone_number': phone}
        password = secrets.token_hex(12)
        data = expect('Registrasi customer uji', go('POST', 'register', {
            **body, 'password': password, 'confirm_password': password,
        }), 200)
        response = request(args.next_port, 'POST', '/api/auth/login-customer', {
            'email': body['email'], 'password': password,
        })
        assert 'token' not in expect('Login melalui Next', response, 200)
        cookie = SimpleCookie(next(value for key, value in response[2].items() if key.lower() == 'set-cookie'))
        return data['id'], data['token'], 'shoplite_customer_token=' + cookie['shoplite_customer_token'].value

    def product(stock, status='active'):
        product_id = 10_000_000 + secrets.randbelow(900_000_000)
        sql(f"INSERT INTO product (id, name, status, stock, price) VALUES ({product_id}, 'Produk Uji', '{status}', {stock}, 125000)")
        return product_id

    def payload(product_id, **extra):
        return {
            'request_id': str(uuid4()), 'product_id': product_id, 'quantity': 1,
            'expected_unit_price': 125000, **extra,
        }

    def stock(product_id):
        return int(sql(f'SELECT stock FROM product WHERE id={product_id}'))

    def counts(customer_id):
        return [
            int(sql(f'SELECT COUNT(*) FROM {table} WHERE {owner}={customer_id}'))
            for table, owner in [('addresses', 'user_id'), ('`order`', 'customer_id'), ('customer_checkouts', 'customer_id')]
        ]

    assert sql('SELECT DATABASE()') == 'shoplite_checkout_test'
    alice, alice_token, alice_cookie = customer()
    bob, bob_token, bob_cookie = customer()
    address = {
        'recipient_name': 'Penerima Uji', 'phone': '081355501234',
        'address_line': 'Jl. Uji No. 10', 'city': 'Bandung', 'province': 'Jawa Barat', 'postal_code': '40111',
    }
    item = product(3)
    initial = payload(item, shipping_address=address, quantity=2)
    expect('Checkout Go tanpa sesi', go('POST', 'checkout', initial), 401)
    expect('Checkout Next tanpa sesi', browser_checkout(initial), 401)
    expect('Checkout Next dari origin berbeda', browser_checkout(initial, alice_cookie, 'cross-site'), 403)
    expect('Harga sudah berubah', browser_checkout({**initial, 'expected_unit_price': 120000}, alice_cookie), 409)
    expect('Jumlah kosong', browser_checkout({**initial, 'quantity': 0}, alice_cookie), 422)
    expect('Subtotal ditentukan server', browser_checkout({**initial, 'subtotal': 1}, alice_cookie), 422)
    expect('Alamat baru tidak lengkap', browser_checkout({**initial, 'shipping_address': {**address, 'postal_code': ''}}, alice_cookie), 422)
    expect('Produk tidak aktif', browser_checkout(payload(product(2, 'inactive'), shipping_address=address), alice_cookie), 409)
    assert stock(item) == 3 and counts(alice) == [0, 0, 0]

    receipt = expect('Checkout dengan alamat baru', browser_checkout(initial, alice_cookie), 201)
    assert receipt['subtotal'] == 250000 and receipt['status'] == 'pending' and receipt['shipping_address'] == address
    assert stock(item) == 1 and counts(alice) == [1, 1, 1]
    assert expect('Retry mengembalikan pesanan yang sama', browser_checkout(initial, alice_cookie), 200) == receipt
    expect('Request ID sama dengan detail berbeda', browser_checkout({**initial, 'quantity': 1}, alice_cookie), 409)
    assert stock(item) == 1 and counts(alice) == [1, 1, 1]
    assert expect('Pemilik bisa membuka pesanan', go('GET', 'checkout/' + initial['request_id'], token=alice_token), 200) == receipt
    expect('Customer lain tidak bisa membuka pesanan', go('GET', 'checkout/' + initial['request_id'], token=bob_token), 404)
    addresses = expect('Alamat baru tersimpan untuk pemilik', go('GET', 'get-addresses', token=alice_token), 200)
    saved_id = addresses[0]['id']
    expect('Alamat akun lain ditolak', browser_checkout(payload(item, address_id=saved_id), bob_cookie), 404)

    # Force a failure after inserting the order but before the transaction commits.
    rolled_back = payload(item, shipping_address=address)
    before_transactions = sql('SELECT COUNT(*) FROM `transaction`')
    sql("CREATE TRIGGER checkout_test_abort BEFORE INSERT ON `transaction` FOR EACH ROW SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'checkout integration rollback'")
    try:
        expect('Kegagalan penyimpanan transaksi', browser_checkout(rolled_back, alice_cookie), 500)
        assert stock(item) == 1 and counts(alice) == [1, 1, 1]
        assert sql('SELECT COUNT(*) FROM `transaction`') == before_transactions
    finally:
        sql('DROP TRIGGER checkout_test_abort')
    expect('Checkout dengan alamat tersimpan', browser_checkout(payload(item, address_id=saved_id), alice_cookie), 201)
    assert stock(item) == 0 and counts(alice) == [1, 2, 2]

    last_unit = product(1)
    with ThreadPoolExecutor(max_workers=2) as pool:
        replies = list(pool.map(lambda cookie: browser_checkout(payload(last_unit, shipping_address=address), cookie), [alice_cookie, bob_cookie]))
    assert sorted(reply[0] for reply in replies) == [201, 409] and stock(last_unit) == 0
    print('Perebutan satu stok dari 2 akun: HTTP 201 dan 409, stok akhir 0', flush=True)

    duplicated_item = product(1)
    duplicate = payload(duplicated_item, address_id=saved_id)
    with ThreadPoolExecutor(max_workers=2) as pool:
        replies = list(pool.map(lambda _: browser_checkout(duplicate, alice_cookie), range(2)))
    assert sorted(reply[0] for reply in replies) == [200, 201] and stock(duplicated_item) == 0
    assert replies[0][1]['data'] == replies[1][1]['data']
    print('Retry paralel dengan request ID yang sama: HTTP 200 dan 201, hanya satu pesanan', flush=True)

    products = [product(3) for _ in range(3)]
    cart = {
        'request_id': str(uuid4()), 'address_id': saved_id,
        'items': [{'product_id': pid, 'quantity': qty, 'expected_unit_price': 125000}
                  for pid, qty in zip(products, [1, 1, 2])],
    }
    previous_payments = int(sql('SELECT COUNT(*) FROM `transaction`'))
    grouped = expect('Tiga produk menghasilkan satu pembayaran', browser_checkout(cart, alice_cookie), 201)
    assert grouped['subtotal'] == 500000 and len(grouped['items']) == 3
    assert expect('Retry keranjang', browser_checkout(cart, alice_cookie), 200) == grouped
    assert int(sql('SELECT COUNT(*) FROM `transaction`')) == previous_payments + 1
    group_id = int(sql(f"SELECT transaction_id FROM customer_checkouts WHERE customer_id={alice} AND request_id='{cart['request_id']}'"))
    assert sql(f'SELECT total_payment FROM `transaction` WHERE id={group_id}') == '500000'
    assert sql(f'SELECT COUNT(*) FROM checkout_transaction_orders WHERE transaction_id={group_id}') == '3'

    sql(f"UPDATE customers SET status='inactive' WHERE id={bob}")
    expect('Akun nonaktif ditolak', browser_checkout(payload(product(1), shipping_address=address), bob_cookie), 403)
    expect('Stok habis ditolak', browser_checkout(payload(item, shipping_address=address), alice_cookie), 409)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--mysql', default='mysql', help='Path to the MySQL command-line client')
    parser.add_argument('--socket', required=True, help='Socket of the isolated shoplite_checkout_test database')
    parser.add_argument('--go-port', type=int, default=18194)
    parser.add_argument('--next-port', type=int, default=13194)
    verify(parser.parse_args())
